package notice

import (
	"context"
	"strings"

	"github.com/zeromicro/go-zero/core/logx"

	"github.com/jiangbyte/light-gozero/common/authctx"
	"github.com/jiangbyte/light-gozero/common/convert"
	"github.com/jiangbyte/light-gozero/common/errorx"
	"github.com/jiangbyte/light-gozero/common/idconvert"
	"github.com/jiangbyte/light-gozero/common/operlog"
	"github.com/jiangbyte/light-gozero/common/perm"
	noticemodel "github.com/jiangbyte/light-gozero/service/system/api/internal/model/notice"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/svc"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/types"
)

type NoticeCreateLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewNoticeCreateLogic(ctx context.Context, svcCtx *svc.ServiceContext) *NoticeCreateLogic {
	return &NoticeCreateLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *NoticeCreateLogic) NoticeCreate(req *types.NoticeCreateReq) (resp *types.IdResp, err error) {
	// 1. 权限与文本校验
	if err := l.svcCtx.RbacGuard.Require(l.ctx, authctx.UserId(l.ctx), perm.SystemNoticeCreate); err != nil {
		return nil, err
	}
	title, content, remark, err := NormalizeNoticeText(req.Title, req.Content, req.Remark, true)
	if err != nil {
		return nil, err
	}
	// 2. 解析类型 / 端侧 / 排序；创建一律草稿，忽略客户端 status
	if strings.TrimSpace(req.Type) == "" {
		return nil, errorx.New(400, "类型不能为空")
	}
	typ, err := ParseNoticeType(req.Type, 0)
	if err != nil {
		return nil, err
	}
	side, err := ParseNoticeSide(req.Side, "")
	if err != nil {
		return nil, err
	}
	sort, err := convert.ParseSort(req.Sort, 0)
	if err != nil {
		return nil, err
	}
	op, _ := idconvert.ParseID(authctx.UserId(l.ctx))
	row := &noticemodel.SysNotice{
		Title: title, Content: content, Type: typ, Status: noticemodel.StatusDraft,
		Side: side, Sort: sort, Remark: remark, CreatedBy: op, UpdatedBy: op,
	}
	// 3. 落库（草稿无 publish_at）
	if err := l.svcCtx.Repo.Notice.Create(l.ctx, row); err != nil {
		return nil, err
	}
	operlog.SetSummary(l.ctx, "创建通知公告「"+SummaryTitle(title)+"」")
	return &types.IdResp{Id: idconvert.FormatID(row.Id)}, nil
}
