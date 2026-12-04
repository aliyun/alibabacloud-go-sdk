// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetUploadBlindWatermarkLinkResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetOssSignedUrl(v string) *GetUploadBlindWatermarkLinkResponseBody
	GetOssSignedUrl() *string
	SetRequestId(v string) *GetUploadBlindWatermarkLinkResponseBody
	GetRequestId() *string
}

type GetUploadBlindWatermarkLinkResponseBody struct {
	// The signed Object Storage Service (OSS) URL used to upload the file.
	//
	// example:
	//
	// https://examplebucket.oss-cn-hangzhou.aliyuncs.com/watermark-demo.png?OSSAccessKeyId=LTAI****&Expires=1893456000&Signature=****
	OssSignedUrl *string `json:"OssSignedUrl,omitempty" xml:"OssSignedUrl,omitempty"`
	// The ID of the request.
	//
	// example:
	//
	// A87DBB05-653A-5E4B-B72B-5F4A1E07****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s GetUploadBlindWatermarkLinkResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetUploadBlindWatermarkLinkResponseBody) GoString() string {
	return s.String()
}

func (s *GetUploadBlindWatermarkLinkResponseBody) GetOssSignedUrl() *string {
	return s.OssSignedUrl
}

func (s *GetUploadBlindWatermarkLinkResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetUploadBlindWatermarkLinkResponseBody) SetOssSignedUrl(v string) *GetUploadBlindWatermarkLinkResponseBody {
	s.OssSignedUrl = &v
	return s
}

func (s *GetUploadBlindWatermarkLinkResponseBody) SetRequestId(v string) *GetUploadBlindWatermarkLinkResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetUploadBlindWatermarkLinkResponseBody) Validate() error {
	return dara.Validate(s)
}
