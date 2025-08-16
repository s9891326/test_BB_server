package grpcutil

import (
	"context"
	"fmt"
	"foundation"
	"foundation/sitelogger"
	"github.com/gin-gonic/gin/binding"
	"net/http"
	platform_proto "proto/platform/go"
	"reflect"

	"github.com/gin-gonic/gin"
	"google.golang.org/grpc"
)

func GinToGrpcImplCall[T, R any](
	c *gin.Context,
	grpcCall func(ctx context.Context, in *T) (*R, error),
	reqSet ...func(any),
) {
	switch c.Request.Method {
	case http.MethodPost, http.MethodPut, http.MethodDelete:
		GinPostToGrpcImplCall(c, grpcCall, reqSet...)
	case http.MethodGet:
		GinGetToGrpcImplCall(c, grpcCall, reqSet...)
	}
}

// GinToGrpcImplCallResp grpcutil包裡面 會返回調用結果的方法
func GinToGrpcImplCallResp[T, R any](
	c *gin.Context,
	grpcCall func(ctx context.Context, in *T) (*R, error),
	bindFunc func(any) error,
	reqSet ...func(any),
) (*R, *T, error) {
	req := new(T)
	vor := reflect.ValueOf(req).Elem().FieldByName("Req")
	if vor.IsValid() {
		reqSub := reflect.New(vor.Type().Elem())
		vor.Set(reqSub)

		if err := bindFunc(reqSub.Interface()); err != nil {
			return nil, nil, err
		}
	}

	for _, set := range reqSet {
		set(req)
	}

	resp, err := grpcCall(c.Request.Context(), req)
	return resp, req, err
}

func GinPostToGrpcImplCall[T, R any](
	c *gin.Context,
	grpcCall func(ctx context.Context, in *T) (*R, error),
	reqSet ...func(any),
) {
	resp, req, err := GinToGrpcImplCallResp(c, grpcCall, c.BindJSON, reqSet...)
	if err != nil {
		sitelogger.CreateSiteLog(c, req, err)
		foundation.FailResponse(
			c,
			platform_proto.ErrorCode_ERRORCODE_INTERNAL_SERVERS,
			"internal server error",
			"",
			err)
		return
	}
	foundation.Success(c, resp)
}

func GinGetToGrpcImplCall[T, R any](
	c *gin.Context,
	grpcCall func(ctx context.Context, in *T) (*R, error),
	reqSet ...func(any),
) {
	resp, req, err := GinToGrpcImplCallResp(c, grpcCall, c.BindQuery, reqSet...)
	if err != nil {
		sitelogger.CreateSiteLog(c, req, err)
		foundation.FailResponse(
			c,
			platform_proto.ErrorCode_ERRORCODE_INTERNAL_SERVERS,
			"internal server error",
			"",
			err)
		return
	}
	foundation.Success(c, resp)
}

func GinGetToGrpc[T, R any](
	c *gin.Context,
	grpcDo func(ctx context.Context, in *T, opts ...grpc.CallOption) (*R, error),
	reqSet ...func(any),
) {

	req := new(T)
	vor := reflect.ValueOf(req).Elem().FieldByName("Req")
	if vor.IsValid() {
		reqSub := reflect.New(vor.Type().Elem())
		vor.Set(reqSub)

		if err := c.BindQuery(reqSub.Interface()); err != nil {
			foundation.FailResponse(
				c,
				platform_proto.ErrorCode_ERRORCODE_BAD_REQUEST,
				"invalid request",
				"",
				err)
			return
		}
	}

	for _, set := range reqSet {
		set(req)
	}

	resp, err := grpcDo(c.Request.Context(), req)
	if err != nil {
		foundation.FailResponse(
			c,
			platform_proto.ErrorCode_ERRORCODE_INTERNAL_SERVERS,
			"internal server error",
			"",
			err)
		return
	}
	foundation.Success(c, resp)
}

func GinPostToGrpcImplReturnStrCall[T, R any](
	c *gin.Context,
	grpcCall func(ctx context.Context, in *T) (*R, error),
	reqSet ...func(any),
) {
	resp, _, err := GinToGrpcImplCallResp(c, grpcCall, c.BindJSON, reqSet...)
	if err != nil {
		foundation.BadRequest(c, "Internal server error")
		return
	}

	if emptyStr, ok := any(resp).(*platform_proto.EmptyStr); ok {
		foundation.Success(c, emptyStr.Message)
		return
	}

	foundation.Success(c, "SUCCESS")
}

func GinPostXFormToStrCall[T, R any](
	c *gin.Context,
	form T,
	call func(context.Context, *T) (R, error),
	reqSet ...func(any),
) {
	if err := c.ShouldBindWith(&form, binding.Form); err != nil {
		foundation.BadRequest(c, err.Error())
		return
	}

	for _, set := range reqSet {
		set(form)
	}

	resp, err := call(c.Request.Context(), &form)
	if err != nil {
		foundation.BadRequest(c, err.Error())
		return
	}

	switch r := any(resp).(type) {
	case string:
		foundation.Success(c, r)
	default:
		foundation.Success(c, fmt.Sprintf("%v", r))
	}
}
