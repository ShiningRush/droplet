package gin

import (
	"github.com/gin-gonic/gin"
	"github.com/shiningrush/droplet/core"
	"github.com/shiningrush/droplet/wrapper"
)

// Wraps exposes the current *gin.Context to the handler via dCtx.Get(gin.ContextKey).
// The Gin context is only valid for the lifetime of the request.
func Wraps(handler core.Handler, opts ...wrapper.SetWrapOpt) func(*gin.Context) {
	return func(ctx *gin.Context) {
		wrapper.HandleHttpInPipeline(wrapper.HandleHttpInPipelineInput{
			Req:            ctx.Request,
			RespWriter:     wrapper.NewResponseWriter(ctx.Writer),
			PathParamsFunc: ctx.Param,
			Handler: func(dCtx core.Context) (interface{}, error) {
				dCtx.Set(gin.ContextKey, ctx)
				return handler(dCtx)
			},
			Opts: opts,
		})
	}
}
