// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetSnapshotErrorFileDownloadLinkResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *GetSnapshotErrorFileDownloadLinkResponseBody
	GetCode() *string
	SetMessage(v string) *GetSnapshotErrorFileDownloadLinkResponseBody
	GetMessage() *string
	SetRequestId(v string) *GetSnapshotErrorFileDownloadLinkResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *GetSnapshotErrorFileDownloadLinkResponseBody
	GetSuccess() *bool
	SetUrl(v string) *GetSnapshotErrorFileDownloadLinkResponseBody
	GetUrl() *string
}

type GetSnapshotErrorFileDownloadLinkResponseBody struct {
	// The return code. A value of 200 indicates success.
	//
	// example:
	//
	// 200
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The returned message. The value is typically successful if the request is successful, or the corresponding error message if an error occurs.
	//
	// example:
	//
	// successful
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The ID of the request.
	//
	// example:
	//
	// 473469C7-***-C83E
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request is successful. Valid values:
	//
	// - true: The request is successful.
	//
	// - false: The request failed.
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
	// The download URL of the error file. The URL is a signed temporary Object Storage Service (OSS) URL and is valid for 1 hour.
	//
	// example:
	//
	// https://a-hbr-temp-cn-hangzhou.oss-cn-hangzhou.aliyuncs.com/job-000***gb6_0.csv?Expires=1649406469&OSSAccessKeyId=LTAI************&Signature=26%2B***KU8%3D
	Url *string `json:"Url,omitempty" xml:"Url,omitempty"`
}

func (s GetSnapshotErrorFileDownloadLinkResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetSnapshotErrorFileDownloadLinkResponseBody) GoString() string {
	return s.String()
}

func (s *GetSnapshotErrorFileDownloadLinkResponseBody) GetCode() *string {
	return s.Code
}

func (s *GetSnapshotErrorFileDownloadLinkResponseBody) GetMessage() *string {
	return s.Message
}

func (s *GetSnapshotErrorFileDownloadLinkResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetSnapshotErrorFileDownloadLinkResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *GetSnapshotErrorFileDownloadLinkResponseBody) GetUrl() *string {
	return s.Url
}

func (s *GetSnapshotErrorFileDownloadLinkResponseBody) SetCode(v string) *GetSnapshotErrorFileDownloadLinkResponseBody {
	s.Code = &v
	return s
}

func (s *GetSnapshotErrorFileDownloadLinkResponseBody) SetMessage(v string) *GetSnapshotErrorFileDownloadLinkResponseBody {
	s.Message = &v
	return s
}

func (s *GetSnapshotErrorFileDownloadLinkResponseBody) SetRequestId(v string) *GetSnapshotErrorFileDownloadLinkResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetSnapshotErrorFileDownloadLinkResponseBody) SetSuccess(v bool) *GetSnapshotErrorFileDownloadLinkResponseBody {
	s.Success = &v
	return s
}

func (s *GetSnapshotErrorFileDownloadLinkResponseBody) SetUrl(v string) *GetSnapshotErrorFileDownloadLinkResponseBody {
	s.Url = &v
	return s
}

func (s *GetSnapshotErrorFileDownloadLinkResponseBody) Validate() error {
	return dara.Validate(s)
}
