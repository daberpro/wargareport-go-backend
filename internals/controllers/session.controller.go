package controllers

import (
	"log"
	"net/http"

	"github.com/daberpro/wargareport-go-backend/internals/dtos"
	"github.com/daberpro/wargareport-go-backend/internals/services"
	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
)

type SessionController struct {
	ss *services.SessionService
}

func NewSessionController(ss *services.SessionService) *SessionController {
	return &SessionController{
		ss: ss,
	}
}

func (sc *SessionController) CreateNewSession(ctx *gin.Context) {
	var sessionBody dtos.SessionRequestBody
	if err := ctx.ShouldBindWith(&sessionBody, binding.JSON); err != nil {
		log.Println(err.Error())
		ctx.JSON(http.StatusInternalServerError, dtos.Response{
			Message: "internal server error",
			Error:   true,
		})
	}
	sc.ss.CreateNewSession(ctx.Request.Context(), sessionBody)
}

func (sc *SessionController) DeleteSessionByAccountId(ctx *gin.Context) {
	accountId := ctx.Param("accountId")
	if err := sc.ss.DeleteSessionByAccountID(ctx.Request.Context(), accountId); err != nil {
		ctx.JSON(err.Code, dtos.Response{
			Message: err.Error.Error(),
			Error:   true,
		})
		return
	}

	ctx.JSON(http.StatusOK, dtos.Response{
		Message: "session deleted",
	})
}

func (sc *SessionController) GetSessionByAccountId(ctx *gin.Context) {
	accountId := ctx.Param("accountId")
	session, err := sc.ss.GetSessionByAccountID(ctx.Request.Context(), accountId)
	if err != nil {
		ctx.JSON(err.Code, dtos.Response{
			Message: err.Error.Error(),
			Error:   true,
		})
		return
	}
	ctx.JSON(http.StatusOK, dtos.Response{
		Message: "Ok",
		Data:    session,
	})
}
