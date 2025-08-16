package foundation

import (
	"bytes"
	"context"
	"log/slog"
	"net/http"
	platform_proto "proto/platform/go"
	"reflect"
	"runtime/debug"

	"github.com/gin-gonic/gin"
	"google.golang.org/grpc"
)

func MaintenanceBlock(c *gin.Context) {
	c.JSON(http.StatusOK, &platform_proto.Empty{
		Data: &platform_proto.Response{
			ErrorCode:    platform_proto.ErrorCode_ERRORCODE_MAINTENANCE_BLOCK,
			ErrorMessage: "",
			Data:         "",
		},
	})
	c.Abort()
}

// failResponse 會回應錯誤到客戶端 若err!=nil會記錄錯誤
//
// 調用後應該直接return
func FailResponse(
	c *gin.Context,
	code platform_proto.ErrorCode,
	message, data string,
	err error,
	ident ...any,
) {

	c.JSON(http.StatusOK, &platform_proto.Empty{
		Data: &platform_proto.Response{
			ErrorCode:    code,
			ErrorMessage: message,
			Data:         data,
		},
	})

	if err != nil {
		s4, s5, s6 := StackInfo()
		slog.Error(
			"failResponse",
			"stack_4", s4,
			"stack_5", s5,
			"stack_6", s6,
			"ident", ident,
			"path", c.FullPath(),
			"error", err.Error())
	}
}

func StackInfo() (s4, s5, s6 string) {
	stackSlice := bytes.Split(debug.Stack(), []byte("\n\t"))
	return string(stackSlice[4]), string(stackSlice[5]), string(stackSlice[6])
}

func SuccessEmpty(c *gin.Context) {
	c.String(http.StatusOK, "{}")
}

func Success(c *gin.Context, data any) {
	c.JSON(http.StatusOK, data)
}

func BadRequest(c *gin.Context, data any) {
	c.JSON(http.StatusBadRequest, data)
}

func GinPostToGrpcResult[T, R any](c *gin.Context,
	grpcDo func(ctx context.Context, in *T, opts ...grpc.CallOption) (*R, error)) (*R, error) {
	req := new(T)
	if err := c.BindJSON(req); err != nil {
		return nil, err
	}
	return grpcDo(c.Request.Context(), req)
}

func GinPostReq[R any](c *gin.Context) (*R, error) {
	req := new(R)
	if err := c.BindJSON(req); err != nil {
		return req, err
	}
	return req, nil
}

func GinPostToGrpc[T, R any](
	c *gin.Context,
	grpcDo func(ctx context.Context, in *T, opts ...grpc.CallOption) (*R, error),
	reqSet ...func(any),
) {
	req := new(T)

	fieldName, vor := func() (string, reflect.Value) {
		tmpVof := reflect.ValueOf(*req).FieldByName("Req")
		if tmpVof.IsValid() {
			return "Req", tmpVof
		}
		return "IdReq", reflect.ValueOf(*req).FieldByName("IdReq")
	}()
	requestValue := reflect.New(vor.Type().Elem())
	if err := c.BindJSON(requestValue.Interface()); err != nil {
		FailResponse(
			c,
			platform_proto.ErrorCode_ERRORCODE_BAD_REQUEST, "invalid request", "", err)
		return
	}
	reflect.ValueOf(req).Elem().FieldByName(fieldName).Set(requestValue)

	for _, set := range reqSet {
		set(req)
	}
	resp, err := grpcDo(c.Request.Context(), req)
	if err != nil {
		FailResponse(c, platform_proto.ErrorCode_ERRORCODE_INTERNAL_SERVERS, "internal server error", "", err)
		return
	}
	Success(c, resp)
}

// RequestProtoUnmarshal 解析pb請求 若過程有錯會對傳入的gin.Context進行錯誤回應
//
// 因此err!=nil應該直接return
func RequestProtoUnmarshal[T any](c *gin.Context, t *T) (*T, error) {
	if err := c.BindJSON(t); err != nil {
		FailResponse(c, platform_proto.ErrorCode_ERRORCODE_PARSE, "", "", err)
		return t, err
	}
	return t, nil
}

func RequestQueryUnmarshal[T any](c *gin.Context, t *T) (*T, error) {
	if err := c.BindQuery(t); err != nil {
		FailResponse(c, platform_proto.ErrorCode_ERRORCODE_PARSE, "", "", err)
		return t, err
	}
	return t, nil
}
