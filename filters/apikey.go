package filters

import (
	"crypto/subtle"
	"net/http"
	"varoom/models"

	beego "github.com/beego/beego/v2/server/web"
	"github.com/beego/beego/v2/server/web/context"
)

const APIKeyHeader = "X-Api-Key"

func RequireAPIKey(apiKey string) beego.FilterFunc {
	return func(ctx *context.Context) {
		got := ctx.Input.Header(APIKeyHeader)
		if subtle.ConstantTimeCompare([]byte(got), []byte(apiKey)) != 1 {
			ctx.Output.SetStatus(http.StatusUnauthorized)
			_ = ctx.Output.JSON(models.ErrorResponse{Error: "unauthorized"}, false, false)
		}
	}
}
