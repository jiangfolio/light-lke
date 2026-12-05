package doc

import (
	"context"
	"strings"

	"github.com/jiangbyte/light-gozero/common/authctx"
	"github.com/jiangbyte/light-gozero/common/errorx"
	"github.com/jiangbyte/light-gozero/common/idconvert"
	"github.com/jiangbyte/light-gozero/common/perm"
	bizfile "github.com/jiangbyte/light-gozero/service/system/api/internal/model/biz/file"
	bizknowledge "github.com/jiangbyte/light-gozero/service/system/api/internal/model/biz/knowledge"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/svc"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
	"gorm.io/gorm"
)

type BizRagDocCreateLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewBizRagDocCreateLogic(ctx context.Context, svcCtx *svc.ServiceContext) *BizRagDocCreateLogic {
	return &BizRagDocCreateLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *BizRagDocCreateLogic) BizRagDocCreate(req *types.BizRagDocCreateReq) (*types.IdResp, error) {
	uidStr := authctx.UserId(l.ctx)
	if err := l.svcCtx.RbacGuard.Require(l.ctx, uidStr, perm.BizRagCreate); err != nil {
		return nil, err
	}
	title := strings.TrimSpace(req.Title)
	if title == "" {
		return nil, errorx.New(400, "标题不能为空")
	}
	kbId, err := idconvert.ParseID(req.KbId)
	if err != nil || kbId == 0 {
		return nil, errorx.New(400, "知识库 ID 无效")
	}
	if _, err := l.svcCtx.Repo.BizRag.FindBaseById(l.ctx, kbId); err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, errorx.New(404, "知识库不存在")
		}
		return nil, err
	}
	fileId, err := idconvert.ParseID(req.FileId)
	if err != nil || fileId == 0 {
		return nil, errorx.New(400, "文件 ID 无效")
	}
	op, _ := idconvert.ParseID(uidStr)

	// 1. 解析文件：优先 biz_file；管理端上传落 sys_file 时镜像一条 biz_file
	bizFileId, err := l.resolveBizFileId(fileId, op)
	if err != nil {
		return nil, err
	}

	doc := &bizknowledge.Doc{
		KbId:        kbId,
		Title:       title,
		FileId:      bizFileId,
		Status:      bizknowledge.StatusEnabled,
		IndexStatus: bizknowledge.IndexPending,
		CreatedBy:   op,
		UpdatedBy:   op,
	}
	if err := l.svcCtx.Repo.BizRag.Create(l.ctx, doc); err != nil {
		return nil, err
	}
	if err := reindexDoc(l.ctx, l.svcCtx, doc); err != nil {
		l.Errorf("reindex after create doc=%d: %v", doc.Id, err)
	}
	return &types.IdResp{Id: idconvert.FormatID(doc.Id)}, nil
}

func (l *BizRagDocCreateLogic) resolveBizFileId(fileId, op uint64) (uint64, error) {
	// 1. 管理端上传返回的是 sys_file.id，与 biz_file 自增 ID 可能撞车：优先按 sys 查，再按 object_key 复用/镜像
	sysRow, sysErr := l.svcCtx.Repo.SysFile.FindById(l.ctx, fileId)
	if sysErr == nil {
		if existing, err := l.svcCtx.Repo.BizFile.FindByObjectKey(l.ctx, sysRow.ObjectKey); err == nil {
			return existing.Id, nil
		} else if err != nil && err != gorm.ErrRecordNotFound {
			return 0, err
		}
		row := &bizfile.BizFile{
			ObjectKey:    sysRow.ObjectKey,
			OriginalName: sysRow.OriginalName,
			ContentType:  sysRow.ContentType,
			SizeBytes:    sysRow.SizeBytes,
			MerkleSha256: sysRow.MerkleSha256,
			ChunkCount:   sysRow.ChunkCount,
			Provider:     sysRow.Provider,
			AccessMode:   sysRow.AccessMode,
			BizType:      "knowledge",
			CreatedBy:    op,
			UpdatedBy:    op,
		}
		if err := l.svcCtx.Repo.BizFile.Create(l.ctx, row); err != nil {
			return 0, err
		}
		return row.Id, nil
	}
	if sysErr != gorm.ErrRecordNotFound {
		return 0, sysErr
	}
	// 2. 非 sys_file：按 biz_file 主键（门户侧文件）
	if _, err := l.svcCtx.Repo.BizFile.FindById(l.ctx, fileId); err == nil {
		return fileId, nil
	} else if err == gorm.ErrRecordNotFound {
		return 0, errorx.New(400, "关联文件不存在")
	} else {
		return 0, err
	}
}
