package controller

import (
	"errors"
	"net/http"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/service/selfupdate"
	"github.com/gin-gonic/gin"
)

func GetSelfUpdateStatus(c *gin.Context) {
	common.ApiSuccess(c, selfupdate.Default().Snapshot())
}

func GetSelfUpdateSource(c *gin.Context) {
	common.ApiSuccess(c, selfupdate.LoadSourceConfig())
}

func UpdateSelfUpdateSource(c *gin.Context) {
	var cfg selfupdate.SourceConfig
	if err := common.DecodeJson(c.Request.Body, &cfg); err != nil {
		common.ApiErrorStatus(c, http.StatusBadRequest, common.NewMessage("Invalid parameters"))
		return
	}
	if err := selfupdate.SaveSourceConfig(cfg); err != nil {
		common.ApiError(c, err)
		return
	}
	common.ApiSuccess(c, selfupdate.LoadSourceConfig())
}

func CheckSelfUpdate(c *gin.Context) {
	res, err := selfupdate.Default().Check(c.Request.Context())
	if err != nil {
		writeSelfUpdateError(c, err)
		return
	}
	common.ApiSuccess(c, res)
}

func ApplySelfUpdate(c *gin.Context) {
	if err := selfupdate.Default().Apply(c.Request.Context()); err != nil {
		writeSelfUpdateError(c, err)
		return
	}
	common.ApiSuccess(c, selfupdate.Default().Snapshot())
}

func RollbackSelfUpdate(c *gin.Context) {
	if err := selfupdate.Default().Rollback(c.Request.Context()); err != nil {
		writeSelfUpdateError(c, err)
		return
	}
	common.ApiSuccess(c, selfupdate.Default().Snapshot())
}

func writeSelfUpdateError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, selfupdate.ErrBusy):
		common.ApiErrorT(c, "An update operation is already in progress")
	case errors.Is(err, selfupdate.ErrDisabled):
		common.ApiErrorT(c, "Online update is disabled on this node")
	case errors.Is(err, selfupdate.ErrNoRollback):
		common.ApiErrorT(c, "No previous binary available for rollback")
	default:
		common.ApiError(c, err)
	}
}
