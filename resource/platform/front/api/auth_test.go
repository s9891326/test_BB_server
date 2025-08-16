package api

import (
	"testing"
)

func Test_userRegisterSendTwoStepVerify(t *testing.T) {
	// type args struct {
	// 	req *platform_proto.SendTwoStepReq
	// }
	// tests := []struct {
	// 	name    string
	// 	args    args
	// 	want    platform_proto.ErrorCode
	// 	wantErr bool
	// }{
	// 	{
	// 		name: "Valid phone request",
	// 		args: args{
	// 			req: &platform_proto.SendTwoStepReq{
	// 				Account:  "+886 0955815552",
	// 				Region:   "TW",
	// 				AuthType: platform_proto.AuthType_AUTHTYPE_PHONE,
	// 				OtpAuthPack: &platform_proto.OTPAuthPackage{
	// 					OtpNumber: "1234",
	// 					OtpCode:   []byte("123456"),
	// 				},
	// 			},
	// 		},
	// 		want:    platform_proto.ErrorCode_ERRORCODE_OK,
	// 		wantErr: false,
	// 	}, {
	// 		name: "Valid phone request 2",
	// 		args: args{
	// 			req: &platform_proto.SendTwoStepReq{
	// 				Account:  "+8860955815552",
	// 				Region:   "TW",
	// 				AuthType: platform_proto.AuthType_AUTHTYPE_PHONE,
	// 				OtpAuthPack: &platform_proto.OTPAuthPackage{
	// 					OtpNumber: "1234",
	// 					OtpCode:   []byte("123456"),
	// 				},
	// 			},
	// 		},
	// 		want:    platform_proto.ErrorCode_ERRORCODE_OK,
	// 		wantErr: false,
	// 	}, {
	// 		name: "Valid phone request 2-2",
	// 		args: args{
	// 			req: &platform_proto.SendTwoStepReq{
	// 				Account:  "+886955815552",
	// 				Region:   "TW",
	// 				AuthType: platform_proto.AuthType_AUTHTYPE_PHONE,
	// 				OtpAuthPack: &platform_proto.OTPAuthPackage{
	// 					OtpNumber: "1234",
	// 					OtpCode:   []byte("123456"),
	// 				},
	// 			},
	// 		},
	// 		want:    platform_proto.ErrorCode_ERRORCODE_OK,
	// 		wantErr: false,
	// 	}, {
	// 		name: "Valid phone request 3",
	// 		args: args{
	// 			req: &platform_proto.SendTwoStepReq{
	// 				Account:  "+9990955815552",
	// 				Region:   "TW",
	// 				AuthType: platform_proto.AuthType_AUTHTYPE_PHONE,
	// 				OtpAuthPack: &platform_proto.OTPAuthPackage{
	// 					OtpNumber: "1234",
	// 					OtpCode:   []byte("123456"),
	// 				},
	// 			},
	// 		},
	// 		want:    platform_proto.ErrorCode_ERRORCODE_AUTH_PHONE,
	// 		wantErr: true,
	// 	},
	// 	{
	// 		name: "Invalid phone number",
	// 		args: args{
	// 			req: &platform_proto.SendTwoStepReq{
	// 				Account:  "invalid_phone",
	// 				Region:   "TW",
	// 				AuthType: platform_proto.AuthType_AUTHTYPE_PHONE,
	// 				OtpAuthPack: &platform_proto.OTPAuthPackage{
	// 					OtpNumber: "1234",
	// 					OtpCode:   []byte("123456"),
	// 				},
	// 			},
	// 		},
	// 		want:    platform_proto.ErrorCode_ERRORCODE_AUTH_PHONE,
	// 		wantErr: true,
	// 	},
	// 	{
	// 		name: "Valid email request",
	// 		args: args{
	// 			req: &platform_proto.SendTwoStepReq{
	// 				Account:  "test@example.com",
	// 				AuthType: platform_proto.AuthType_AUTHTYPE_MAIL,
	// 				OtpAuthPack: &platform_proto.OTPAuthPackage{
	// 					OtpNumber: "1234",
	// 					OtpCode:   []byte("123456"),
	// 				},
	// 			},
	// 		},
	// 		want:    platform_proto.ErrorCode_ERRORCODE_OK,
	// 		wantErr: false,
	// 	},
	// 	{
	// 		name: "Invalid email format",
	// 		args: args{
	// 			req: &platform_proto.SendTwoStepReq{
	// 				Account:  "invalid_email",
	// 				AuthType: platform_proto.AuthType_AUTHTYPE_MAIL,
	// 				OtpAuthPack: &platform_proto.OTPAuthPackage{
	// 					OtpNumber: "1234",
	// 					OtpCode:   []byte("123456"),
	// 				},
	// 			},
	// 		},
	// 		want:    platform_proto.ErrorCode_ERRORCODE_AUTH_EMAIL,
	// 		wantErr: true,
	// 	},
	// 	{
	// 		name: "Missing OTP code",
	// 		args: args{
	// 			req: &platform_proto.SendTwoStepReq{
	// 				Account:  "test@example.com",
	// 				AuthType: platform_proto.AuthType_AUTHTYPE_PHONE,
	// 				OtpAuthPack: &platform_proto.OTPAuthPackage{
	// 					OtpNumber: "1234",
	// 					OtpCode:   []byte(""),
	// 				},
	// 			},
	// 		},
	// 		want:    platform_proto.ErrorCode_ERRORCODE_AUTH_CODE,
	// 		wantErr: true,
	// 	},
	// 	{
	// 		name: "Missing OTP number",
	// 		args: args{
	// 			req: &platform_proto.SendTwoStepReq{
	// 				Account:  "test@example.com",
	// 				AuthType: platform_proto.AuthType_AUTHTYPE_PHONE,
	// 				OtpAuthPack: &platform_proto.OTPAuthPackage{
	// 					OtpNumber: "",
	// 					OtpCode:   []byte("123456"),
	// 				},
	// 			},
	// 		},
	// 		want:    platform_proto.ErrorCode_ERRORCODE_AUTH_CODE,
	// 		wantErr: true,
	// 	},
	// 	{
	// 		name: "Missing region for phone",
	// 		args: args{
	// 			req: &platform_proto.SendTwoStepReq{
	// 				Account:  "1234567890",
	// 				AuthType: platform_proto.AuthType_AUTHTYPE_PHONE,
	// 				OtpAuthPack: &platform_proto.OTPAuthPackage{
	// 					OtpNumber: "1234",
	// 					OtpCode:   []byte("123456"),
	// 				},
	// 			},
	// 		},
	// 		want:    platform_proto.ErrorCode_ERRORCODE_AUTH_CODE,
	// 		wantErr: true,
	// 	},
	// }
	// for _, tt := range tests {
	// 	t.Run(tt.name, func(t *testing.T) {
	// 		got, err := validateAccountFormat(tt.args.req.AuthType, tt.args.req.Account, tt.args.req.Region)
	// 		if (err != nil) != tt.wantErr {
	// 			t.Errorf("userRegisterSendTwoStepVerify() Name=%s error = %v, wantErr %v", tt.name, err, tt.wantErr)
	// 			return
	// 		}
	// 		if !reflect.DeepEqual(got, tt.want) {
	// 			t.Errorf("userRegisterSendTwoStepVerify() Name=%s = %v, want %v", tt.name, got, tt.want)
	// 		}
	// 	})
	// }
}
