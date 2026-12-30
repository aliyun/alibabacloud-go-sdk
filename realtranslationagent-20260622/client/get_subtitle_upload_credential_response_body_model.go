// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetSubtitleUploadCredentialResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *GetSubtitleUploadCredentialResponseBody
	GetCode() *string
	SetData(v *GetSubtitleUploadCredentialResponseBodyData) *GetSubtitleUploadCredentialResponseBody
	GetData() *GetSubtitleUploadCredentialResponseBodyData
	SetMessage(v string) *GetSubtitleUploadCredentialResponseBody
	GetMessage() *string
	SetRequestId(v string) *GetSubtitleUploadCredentialResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *GetSubtitleUploadCredentialResponseBody
	GetSuccess() *bool
}

type GetSubtitleUploadCredentialResponseBody struct {
	// The return code.
	//
	// example:
	//
	// SUCCESS
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The business data.
	Data *GetSubtitleUploadCredentialResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// The return message.
	//
	// example:
	//
	// success
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 9F80A58B-DFBA-55A1-B9D2-819B32904127
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request is successful.
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s GetSubtitleUploadCredentialResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetSubtitleUploadCredentialResponseBody) GoString() string {
	return s.String()
}

func (s *GetSubtitleUploadCredentialResponseBody) GetCode() *string {
	return s.Code
}

func (s *GetSubtitleUploadCredentialResponseBody) GetData() *GetSubtitleUploadCredentialResponseBodyData {
	return s.Data
}

func (s *GetSubtitleUploadCredentialResponseBody) GetMessage() *string {
	return s.Message
}

func (s *GetSubtitleUploadCredentialResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetSubtitleUploadCredentialResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *GetSubtitleUploadCredentialResponseBody) SetCode(v string) *GetSubtitleUploadCredentialResponseBody {
	s.Code = &v
	return s
}

func (s *GetSubtitleUploadCredentialResponseBody) SetData(v *GetSubtitleUploadCredentialResponseBodyData) *GetSubtitleUploadCredentialResponseBody {
	s.Data = v
	return s
}

func (s *GetSubtitleUploadCredentialResponseBody) SetMessage(v string) *GetSubtitleUploadCredentialResponseBody {
	s.Message = &v
	return s
}

func (s *GetSubtitleUploadCredentialResponseBody) SetRequestId(v string) *GetSubtitleUploadCredentialResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetSubtitleUploadCredentialResponseBody) SetSuccess(v bool) *GetSubtitleUploadCredentialResponseBody {
	s.Success = &v
	return s
}

func (s *GetSubtitleUploadCredentialResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetSubtitleUploadCredentialResponseBodyData struct {
	// The folder.
	Dir *string `json:"Dir,omitempty" xml:"Dir,omitempty"`
	// The expiration time in UNIX seconds.
	//
	// example:
	//
	// 1798561480
	ExpireTime *int64 `json:"ExpireTime,omitempty" xml:"ExpireTime,omitempty"`
	// The upload endpoint.
	//
	// example:
	//
	// https://gtm-translate-service-prod.oss-cn-zhangjiakou.aliyuncs.com
	Host *string `json:"Host,omitempty" xml:"Host,omitempty"`
	// The object key used for uploading.
	ObjectKey *string `json:"ObjectKey,omitempty" xml:"ObjectKey,omitempty"`
	// The credential scope.
	//
	// example:
	//
	// STS.jpiobVqGjSgca3as8LMSQspco/20261229/cn-zhangjiakou/oss/aliyun_v4_request
	OssCredential *string `json:"OssCredential,omitempty" xml:"OssCredential,omitempty"`
	// The signature time.
	//
	// example:
	//
	// 20261229T160940Z
	OssDate *string `json:"OssDate,omitempty" xml:"OssDate,omitempty"`
	// The signature version.
	//
	// example:
	//
	// OSS4-HMAC-SHA256
	OssSignatureVersion *string `json:"OssSignatureVersion,omitempty" xml:"OssSignatureVersion,omitempty"`
	// The upload policy.
	//
	// example:
	//
	// eyJleHBpcmF0aW9uIjoiMjAyNi0xMi0yOVQxNjoyNDo0MC43MzRaIiwiY29uZGl0aW9ucyI6W3siYnVja2V0IjoiZ3RtLXRyYW5zbGF0ZS1zZXJ2aWNlLXByb2QifSx7Ingtb3NzLXNpZ25hdHVyZS12ZXJzaW9uIjoiT1NTNC1ITUFDLVNIQTI1NiJ9LHsieC1vc3MtY3JlZGVudGlhbCI6IlNUUy5qcGlvYlZxR2pTZ2NhM2FzOExNU1FzcGNvLzIwMjYxMjI5L2NuLXpoYW5namlha291L29zcy9hbGl5dW5fdjRfcmVxdWVzdCJ9LHsieC1vc3MtZGF0ZSI6IjIwMjYxMjI5VDE2MDk0MFoifSx7Ingtb3NzLXNlY3VyaXR5LXRva2VuIjoiQ0FJUzRBSjFxNkZ0NUIyeWZTaklpN1BjSk5qaW5KaEw1S1dJWXhYUWx6Z1pRZHg5bkxYSWpUejJJSGhNZjNGdEF1d2Z0L1UwbVdGVzdmb1NscnA2U0p0SVhsZUNadEY5NG94TjloMmdiNGZiNHpaa05uWEExTS9MSTNPYUxqS205dTJ3Q3J5TFliR3dVL09wYkUrKzVVMFg2TERtZERLa2NrVzRPSm1TOC9CT1pjZ1dXUS9LQmxndlJxMGhSRzFZcGRRZEtHSGFPTnUwTHhmdW1SQ3dOa2R6dlJkbWdtNE5nc2JXZ08va3MwT0MxQUNubXJkTS9kdXBlc0wwTVBNQlpza3ZENDJIdThWdGJiZkUzU0pxN0J4SHlieDdscVFzKzAyYzVvbkdXd1FLdjB6ZllyR0pvNE0wY0Y5akxxY21IdXRZdHZINmp2bHhwdUdXakludDFSZEdNS1JIWGo3WUFaeTYzZERZQ0hSdG0yZWN0MTJSMFIzdXBUUHZYdkdkMjJ0TUNmbnJLSnJJOTRkdkFHdlJHTTRSTzlETHE1NVdHZUZicnoycFAweXZ1ay9Zbi9TN0FTdUdFL1FFU1RhaFBUdjd0UVJjRHZzV0N5V01YOEVnQWZhK0dzZHVHb0FCckFQU21uNmM2Uzk3TlU4N3NVT0ZyVkUxYWxjZGpOdUhZQXAxUlpQeWg2YU11QnViaGlrQ0JFQVhFZndMakw2U0RLMXE4ZkZxSmx5VjVFOU5tV0RaY09ZVGZCMVhQNWZqcFdUNWVjRjkrZktva21JdFZGQlRvK2NZS0xBVHZ6ZTdpMEhNbkhwa0JIT2RxcUp5M3BqbW1Kd3RmOU4zdzZHMkJobUlocEZZZXRjZ0FBPT0ifSxbImNvbnRlbnQtbGVuZ3RoLXJhbmdlIiwxLDIwOTcxNTJdLFsiZXEiLCIkc3VjY2Vzc19hY3Rpb25fc3RhdHVzIiwiMjAwIl0sWyJlcSIsIiRrZXkiLCJ2aWRlby10cmFuc2xhdGUvY3VzdG9tLXN1YnRpdGxlLzY4NjQ1L3VwbG9hZC9zdWJ0aXRsZS5zcnQi****
	Policy *string `json:"Policy,omitempty" xml:"Policy,omitempty"`
	// The security token.
	//
	// example:
	//
	// CAIS4AJ1q6Ft5B2yfSjIi7PcJNjinJhL5KWIYxXQlzgZQdx9nLXIjTz2IHhMf3FtAuwft/U0mWFW7foSlrp6SJtIXleCZtF94oxN9h2gb4fb4zZkNnXA1M/LI3OaLjKm9u2wCryLYbGwU/OpbE++5U0X6LDmdDKkckW4OJmS8/BOZcgWWQ/KBlgvRq0hRG1YpdQdKGHaONu0LxfumRCwNkdzvRdmgm4NgsbWgO/ks0OC1ACnmrdM/dupesL0MPMBZskvD42Hu8VtbbfE3SJq7BxHybx7lqQs+02c5onGWwQKv0zfYrGJo4M0cF9jLqcmHutYtvH6jvlxpuGWjInt1RdGMKRHXj7YAZy63dDYCHRtm2ect12R0R3upTPvXvGd22tMCfnrKJrI94dvAGvRGM4RO9DLq55WGeFbrz2pP0yvuk/Yn/S7ASuGE/QESTahPTv7tQRcDvsWCyWMX8EgAfa+GsduGoABrAPSmn6c6S97NU87sUOFrVE1alcdjNuHYAp1RZPyh6aMuBubhikCBEAXEfwLjL6SDK1q8fFqJlyV5E9NmWDZcOYTfB1XP5fjpWT5ecF9+fKokmItVFBTo+cYKLATvze7i0HMnHpkBHOdqqJy3pjmmJwtf9N3w6G2BhmIhpFYetcg****
	SecurityToken *string `json:"SecurityToken,omitempty" xml:"SecurityToken,omitempty"`
	// The signature.
	//
	// example:
	//
	// 4f43116fdd823b46f3f9972d2c448f87bbb61f8ed186897aaf737af38df4****
	Signature *string `json:"Signature,omitempty" xml:"Signature,omitempty"`
}

func (s GetSubtitleUploadCredentialResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s GetSubtitleUploadCredentialResponseBodyData) GoString() string {
	return s.String()
}

func (s *GetSubtitleUploadCredentialResponseBodyData) GetDir() *string {
	return s.Dir
}

func (s *GetSubtitleUploadCredentialResponseBodyData) GetExpireTime() *int64 {
	return s.ExpireTime
}

func (s *GetSubtitleUploadCredentialResponseBodyData) GetHost() *string {
	return s.Host
}

func (s *GetSubtitleUploadCredentialResponseBodyData) GetObjectKey() *string {
	return s.ObjectKey
}

func (s *GetSubtitleUploadCredentialResponseBodyData) GetOssCredential() *string {
	return s.OssCredential
}

func (s *GetSubtitleUploadCredentialResponseBodyData) GetOssDate() *string {
	return s.OssDate
}

func (s *GetSubtitleUploadCredentialResponseBodyData) GetOssSignatureVersion() *string {
	return s.OssSignatureVersion
}

func (s *GetSubtitleUploadCredentialResponseBodyData) GetPolicy() *string {
	return s.Policy
}

func (s *GetSubtitleUploadCredentialResponseBodyData) GetSecurityToken() *string {
	return s.SecurityToken
}

func (s *GetSubtitleUploadCredentialResponseBodyData) GetSignature() *string {
	return s.Signature
}

func (s *GetSubtitleUploadCredentialResponseBodyData) SetDir(v string) *GetSubtitleUploadCredentialResponseBodyData {
	s.Dir = &v
	return s
}

func (s *GetSubtitleUploadCredentialResponseBodyData) SetExpireTime(v int64) *GetSubtitleUploadCredentialResponseBodyData {
	s.ExpireTime = &v
	return s
}

func (s *GetSubtitleUploadCredentialResponseBodyData) SetHost(v string) *GetSubtitleUploadCredentialResponseBodyData {
	s.Host = &v
	return s
}

func (s *GetSubtitleUploadCredentialResponseBodyData) SetObjectKey(v string) *GetSubtitleUploadCredentialResponseBodyData {
	s.ObjectKey = &v
	return s
}

func (s *GetSubtitleUploadCredentialResponseBodyData) SetOssCredential(v string) *GetSubtitleUploadCredentialResponseBodyData {
	s.OssCredential = &v
	return s
}

func (s *GetSubtitleUploadCredentialResponseBodyData) SetOssDate(v string) *GetSubtitleUploadCredentialResponseBodyData {
	s.OssDate = &v
	return s
}

func (s *GetSubtitleUploadCredentialResponseBodyData) SetOssSignatureVersion(v string) *GetSubtitleUploadCredentialResponseBodyData {
	s.OssSignatureVersion = &v
	return s
}

func (s *GetSubtitleUploadCredentialResponseBodyData) SetPolicy(v string) *GetSubtitleUploadCredentialResponseBodyData {
	s.Policy = &v
	return s
}

func (s *GetSubtitleUploadCredentialResponseBodyData) SetSecurityToken(v string) *GetSubtitleUploadCredentialResponseBodyData {
	s.SecurityToken = &v
	return s
}

func (s *GetSubtitleUploadCredentialResponseBodyData) SetSignature(v string) *GetSubtitleUploadCredentialResponseBodyData {
	s.Signature = &v
	return s
}

func (s *GetSubtitleUploadCredentialResponseBodyData) Validate() error {
	return dara.Validate(s)
}
