package doc

import (
	"context"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"github.com/jiangbyte/light-gozero/common/convert"
	"github.com/jiangbyte/light-gozero/common/errorx"
	"github.com/jiangbyte/light-gozero/common/idconvert"
	"github.com/jiangbyte/light-gozero/common/rag"
	"github.com/jiangbyte/light-gozero/common/ragdoc"
	bizknowledge "github.com/jiangbyte/light-gozero/service/system/api/internal/model/biz/knowledge"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/svc"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/types"
)

func toItem(d *bizknowledge.Doc, fileName string) types.BizRagDocItem {
	return types.BizRagDocItem{
		Id:          idconvert.FormatID(d.Id),
		KbId:        idconvert.FormatID(d.KbId),
		Title:       d.Title,
		FileId:      idconvert.FormatID(d.FileId),
		FileName:    fileName,
		Status:      convert.Int64ToString(d.Status),
		IndexStatus: convert.Int64ToString(d.IndexStatus),
		IndexError:  d.IndexError,
		ChunkCount:  convert.IntToString(d.ChunkCount),
		CreatedBy:   idconvert.FormatID(d.CreatedBy),
		UpdatedBy:   idconvert.FormatID(d.UpdatedBy),
		CreatedAt:   convert.TimeToString(d.CreatedAt),
		UpdatedAt:   convert.TimeToString(d.UpdatedAt),
	}
}

func truncateErr(s string, max int) string {
	s = strings.TrimSpace(s)
	if max <= 0 || utf8.RuneCountInString(s) <= max {
		return s
	}
	return string([]rune(s)[:max])
}

// reindexDoc 事务外：抽文本 → 向量入库 → 更新 index_*。
func reindexDoc(ctx context.Context, svcCtx *svc.ServiceContext, d *bizknowledge.Doc) error {
	if svcCtx.RAG == nil {
		return errorx.New(500, "向量服务未配置")
	}
	_ = svcCtx.Repo.BizRag.UpdateFields(ctx, d.Id, map[string]any{
		"index_status": bizknowledge.IndexPending,
		"index_error":  "",
	})
	file, err := svcCtx.Repo.BizFile.FindById(ctx, d.FileId)
	if err != nil {
		return errorx.New(400, "关联文件不存在")
	}
	// 1. 扩展名或 Content-Type 任一可识别即可（中文名清洗后可能只剩无点号后缀）
	if !ragdoc.IsIndexable(file.OriginalName, file.ContentType) &&
		!ragdoc.IsImageExt(strings.TrimPrefix(strings.ToLower(filepath.Ext(file.OriginalName)), ".")) &&
		!strings.HasPrefix(strings.ToLower(file.ContentType), "image/") {
		_ = svcCtx.Repo.BizRag.UpdateFields(ctx, d.Id, map[string]any{
			"index_status": bizknowledge.IndexFail,
			"index_error":  "不支持的文件类型",
			"chunk_count":  0,
		})
		return errorx.New(400, "仅支持 txt/md/pdf/图片")
	}
	store, err := svcCtx.FileStore.Get(ctx)
	if err != nil {
		return errorx.New(500, "对象存储不可用")
	}
	// 2. 清旧向量
	_ = svcCtx.RAG.DeleteByDoc(ctx, d.Id)

	// 3. 图片不入文本向量（对话侧多模态识图）；文档仍可保存与展示
	ext := strings.ToLower(strings.TrimPrefix(filepath.Ext(file.OriginalName), "."))
	if ragdoc.IsImageExt(ext) || strings.HasPrefix(strings.ToLower(file.ContentType), "image/") {
		return svcCtx.Repo.BizRag.UpdateFields(ctx, d.Id, map[string]any{
			"index_status": bizknowledge.IndexOK,
			"index_error":  "图片不入向量，请在对话中识图",
			"chunk_count":  0,
		})
	}

	rc, _, err := store.Open(ctx, file.ObjectKey)
	if err != nil {
		_ = svcCtx.Repo.BizRag.UpdateFields(ctx, d.Id, map[string]any{
			"index_status": bizknowledge.IndexFail,
			"index_error":  "读取对象失败",
			"chunk_count":  0,
		})
		return errorx.New(500, "读取对象失败")
	}
	text, err := ragdoc.ExtractText(file.OriginalName, file.ContentType, rc, 0)
	_ = rc.Close()
	if err != nil {
		detail := truncateErr(err.Error(), 400)
		_ = svcCtx.Repo.BizRag.UpdateFields(ctx, d.Id, map[string]any{
			"index_status": bizknowledge.IndexFail,
			"index_error":  detail,
			"chunk_count":  0,
		})
		return errorx.New(500, "文本抽取失败: "+detail)
	}
	if strings.TrimSpace(text) == "" {
		_ = svcCtx.Repo.BizRag.UpdateFields(ctx, d.Id, map[string]any{
			"index_status": bizknowledge.IndexFail,
			"index_error":  "抽取文本为空（扫描版 PDF 可能无文字层）",
			"chunk_count":  0,
		})
		return errorx.New(400, "抽取文本为空")
	}
	chunks := ragdoc.ChunkText(text)
	if len(chunks) == 0 {
		_ = svcCtx.Repo.BizRag.UpdateFields(ctx, d.Id, map[string]any{
			"index_status": bizknowledge.IndexFail,
			"index_error":  "分块结果为空",
			"chunk_count":  0,
		})
		return errorx.New(400, "分块结果为空")
	}
	name := d.Title
	if name == "" {
		name = file.OriginalName
	}
	kbName := ""
	if d.KbId > 0 {
		if base, e := svcCtx.Repo.BizRag.FindBaseById(ctx, d.KbId); e == nil {
			kbName = base.Name
			if base.Status != bizknowledge.StatusEnabled {
				_ = svcCtx.Repo.BizRag.UpdateFields(ctx, d.Id, map[string]any{
					"index_status": bizknowledge.IndexFail,
					"index_error":  "所属知识库已停用",
					"chunk_count":  0,
				})
				return errorx.New(400, "所属知识库已停用")
			}
		}
	}
	if err := svcCtx.RAG.IndexChunks(ctx, rag.IndexMeta{
		Scope:    rag.ScopeKB,
		KbID:     d.KbId,
		KbName:   kbName,
		DocID:    d.Id,
		FileID:   file.Id,
		FileName: name,
	}, chunks); err != nil {
		detail := truncateErr(err.Error(), 400)
		_ = svcCtx.Repo.BizRag.UpdateFields(ctx, d.Id, map[string]any{
			"index_status": bizknowledge.IndexFail,
			"index_error":  detail,
			"chunk_count":  0,
		})
		return errorx.New(500, "向量入库失败: "+detail)
	}
	return svcCtx.Repo.BizRag.UpdateFields(ctx, d.Id, map[string]any{
		"index_status": bizknowledge.IndexOK,
		"index_error":  "",
		"chunk_count":  len(chunks),
	})
}
