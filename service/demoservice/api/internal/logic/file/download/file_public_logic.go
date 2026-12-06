// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package download

import (
	"context"

	"github.com/jiangbyte/light-gozero/service/demoservice/api/internal/svc"
	"github.com/jiangbyte/light-gozero/service/demoservice/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type FilePublicLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewFilePublicLogic(ctx context.Context, svcCtx *svc.ServiceContext) *FilePublicLogic {
	return &FilePublicLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *FilePublicLogic) FilePublic(req *types.FileHeadReq) error {
	// todo: add your logic here and delete this line

	return nil
}
