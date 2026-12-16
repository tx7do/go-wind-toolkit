package server

import (
	"context"
	nethttp "net/http"
	"strings"

	"github.com/go-kratos/kratos/v2/middleware"
	"github.com/go-kratos/kratos/v2/middleware/logging"
	"github.com/go-kratos/kratos/v2/transport/http"

	swaggerUI "github.com/tx7do/kratos-swagger-ui"

	"github.com/tx7do/kratos-bootstrap/bootstrap"
	bLogger "github.com/tx7do/kratos-bootstrap/logger"
	"github.com/tx7do/kratos-bootstrap/rpc"

	"{{.Module}}/app/{{lower .Service}}/service/cmd/server/assets"
	"{{.Module}}/app/{{lower .Service}}/service/internal/service"
	{{apiPackageAlias (lower .Service) .ApiPackageVersion}} "{{.Module}}/api/gen/go/{{lower .Service}}/service/{{lower .ApiPackageVersion}}"
)

type RestMiddlewares []middleware.Middleware

// AccessTokenChecker 访问令牌校验器最小接口。生成骨架不内置鉴权体系,接入
// 鉴权后在 wiring 传入实现(可用适配器包装各项目鉴权包的全量接口),大请求体
// (>1MiB)的请求才会放行;未注入(nil)时超过未认证上限的请求一律 401。
type AccessTokenChecker interface {
	IsValidAccessToken(ctx context.Context, accessToken string, skipRedis bool) bool
}

const (
	// maxRequestBody 全站请求体上限。需容纳 base64 编码后的 50MiB 上传体
	// (base64 膨胀 4/3)与 JSON 结构开销;比它更小的请求不受影响。
	maxRequestBody = 50<<20*4/3 + 4<<20

	// maxUnauthenticatedBody 未认证请求体上限。kratos 生成的 handler 在
	// 中间件之前 ctx.Bind(内部 io.ReadAll 整个 body),不设上限未认证请求
	// 即可用超大 JSON 打爆内存。
	maxUnauthenticatedBody = 1 << 20
)

// requestBodyGuard 挂在整个 REST 服务最外层(mux 之前),给所有请求封顶:
//   - 声明长度超过 maxRequestBody:直接 413,不读 body;
//   - 声明长度超过 maxUnauthenticatedBody(或长度未知):必须携带有效访问令牌,
//     否则 401,不读 body——大 body 的合法场景(上传/批量导入)都是已登录
//     操作,免鉴权端点没有大 body 的需求;
//   - 其余请求:只套 MaxBytesReader 兜底。
//
// 之所以在 Handler 外层包 Filter 而不是挂 kratos 中间件:后者的执行点在
// handler 内部,晚于 ctx.Bind / FormFile 的 body 读取。
func requestBodyGuard(checker AccessTokenChecker) func(nethttp.Handler) nethttp.Handler {
	return func(next nethttp.Handler) nethttp.Handler {
		return nethttp.HandlerFunc(func(w nethttp.ResponseWriter, r *nethttp.Request) {
			if r.ContentLength > maxRequestBody {
				nethttp.Error(w, "request entity too large", nethttp.StatusRequestEntityTooLarge)
				return
			}

			limit := int64(maxUnauthenticatedBody)

			switch {
			case r.ContentLength > maxUnauthenticatedBody:
				// 大 body:先认证,再放行读取。
				if !hasValidAccessToken(r, checker) {
					nethttp.Error(w, "missing or invalid bearer token", nethttp.StatusUnauthorized)
					return
				}
				limit = maxRequestBody
			case r.ContentLength < 0:
				// 长度未知(chunked):有有效令牌才允许超过未认证上限。
				if hasValidAccessToken(r, checker) {
					limit = maxRequestBody
				}
			}

			r.Body = nethttp.MaxBytesReader(w, r.Body, limit)
			next.ServeHTTP(w, r)
		})
	}
}

// hasValidAccessToken 在读取 body 之前校验 Bearer 令牌。
func hasValidAccessToken(r *nethttp.Request, checker AccessTokenChecker) bool {
	if checker == nil {
		return false
	}
	token := bearerToken(r)
	if token == "" {
		return false
	}
	return checker.IsValidAccessToken(r.Context(), token, false)
}

// bearerToken 从 Authorization 头提取 Bearer 令牌,与 kratos-authn 的
// AuthFromMD 同口径(scheme 大小写不敏感)。
func bearerToken(r *nethttp.Request) string {
	scheme, token, ok := strings.Cut(r.Header.Get("Authorization"), " ")
	if !ok || !strings.EqualFold(scheme, "Bearer") {
		return ""
	}
	return strings.TrimSpace(token)
}

// NewRestMiddleware 创建中间件
func NewRestMiddleware(
	ctx *bootstrap.Context,
) RestMiddlewares {
	var ms []middleware.Middleware
	ms = append(ms, logging.Server(bLogger.AsKratosLogger(ctx.GetLogger())))

	return ms
}

// NewRestServer create a REST server.
func NewRestServer(
	ctx *bootstrap.Context,

	middlewares RestMiddlewares,

	accessTokenChecker AccessTokenChecker,
{{range $key, $value := .Services}}
	{{camel $key}}Service *service.{{pascal $key}}Service,
{{- end}}
	// register:param ── 新模块服务形参在此行后注册(make register 工具锚点,勿删)
) (*http.Server, error) {
	cfg := ctx.GetConfig()

	if cfg == nil || cfg.Server == nil || cfg.Server.Rest == nil {
		return nil, nil
	}

	srv, err := rpc.CreateRestServer(cfg, middlewares...)
	if err != nil {
		return nil, err
	}

	// 全站请求体护栏包在最外层(CORS/pprof 过滤器与路由都在其内层),
	// 使 401/413 的判定发生在任何 body 读取之前。
	srv.Handler = requestBodyGuard(accessTokenChecker)(srv.Handler)

{{range $key, $value := .Services}}
	{{apiPackageAlias (lower $.Service) $.ApiPackageVersion}}.Register{{pascal $key}}ServiceHTTPServer(srv, {{camel $key}}Service)
{{- end}}

	// register:route ── 新模块路由在此行后注册(make register 工具锚点,勿删)

	if cfg.GetServer().GetRest().GetEnableSwagger() {
		swaggerUI.RegisterSwaggerUIServerWithOption(
			srv,
			swaggerUI.WithTitle("{{pascal .Project}} {{.Service}} Service"),
			swaggerUI.WithMemoryData(assets.OpenApiData, "yaml"),
		)
	}

	return srv, nil
}
