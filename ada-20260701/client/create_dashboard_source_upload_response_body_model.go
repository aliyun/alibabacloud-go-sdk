// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateDashboardSourceUploadResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetExpiresAt(v int64) *CreateDashboardSourceUploadResponseBody
	GetExpiresAt() *int64
	SetFormFields(v map[string]*string) *CreateDashboardSourceUploadResponseBody
	GetFormFields() map[string]*string
	SetRequestId(v string) *CreateDashboardSourceUploadResponseBody
	GetRequestId() *string
	SetUploadId(v string) *CreateDashboardSourceUploadResponseBody
	GetUploadId() *string
	SetUploadUrl(v string) *CreateDashboardSourceUploadResponseBody
	GetUploadUrl() *string
}

type CreateDashboardSourceUploadResponseBody struct {
	// The expiration time of the upload ticket and the signed form. The value is a UNIX timestamp in milliseconds. The ticket is valid for 15 minutes from the time of creation. If you submit a request after the ticket expires, the 410 SourceUpload.Expired error is returned.
	//
	// example:
	//
	// 1795166100000
	ExpiresAt *int64 `json:"ExpiresAt,omitempty" xml:"ExpiresAt,omitempty"`
	// The key-value pairs of the signed fields required for form upload. When you submit the upload request, these fields must be placed before the file field. Keep them secure to prevent leakage.
	//
	// example:
	//
	// {"key":"tmp-resource/0123456789abcdef0123456789abcdef/source.json","policy":"eyJleHBpcmF0aW9uIjoiMjAyNi0xMS0yMFQwOToxNTowMFoifQ==","OSSAccessKeyId":"STS.ExampleAccessKeyId","signature":"exampleSignatureValue=","x-oss-security-token":"exampleSecurityToken","x-oss-forbid-overwrite":"true","Content-Type":"application/json"}
	FormFields map[string]*string `json:"FormFields,omitempty" xml:"FormFields,omitempty"`
	// The unique identity of the request. This ID is used for Tracing Analysis and troubleshooting.
	//
	// example:
	//
	// 0A1B2C3D-4E5F-6789-ABCD-EF0123456789
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The ID of the signed temporary upload ticket. After the upload is complete, pass this ID as is to the SourceUploadId parameter of CreateDashboard or UpdateDashboard.
	//
	// example:
	//
	// dsu_exampleUploadTicketPayload.0123456789abcdef0123456789abcdef0123456789a
	UploadId *string `json:"UploadId,omitempty" xml:"UploadId,omitempty"`
	// The OSS URL that receives the multipart/form-data POST upload request.
	//
	// example:
	//
	// https://example-bucket.oss-cn-hangzhou.aliyuncs.com
	UploadUrl *string `json:"UploadUrl,omitempty" xml:"UploadUrl,omitempty"`
}

func (s CreateDashboardSourceUploadResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CreateDashboardSourceUploadResponseBody) GoString() string {
	return s.String()
}

func (s *CreateDashboardSourceUploadResponseBody) GetExpiresAt() *int64 {
	return s.ExpiresAt
}

func (s *CreateDashboardSourceUploadResponseBody) GetFormFields() map[string]*string {
	return s.FormFields
}

func (s *CreateDashboardSourceUploadResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CreateDashboardSourceUploadResponseBody) GetUploadId() *string {
	return s.UploadId
}

func (s *CreateDashboardSourceUploadResponseBody) GetUploadUrl() *string {
	return s.UploadUrl
}

func (s *CreateDashboardSourceUploadResponseBody) SetExpiresAt(v int64) *CreateDashboardSourceUploadResponseBody {
	s.ExpiresAt = &v
	return s
}

func (s *CreateDashboardSourceUploadResponseBody) SetFormFields(v map[string]*string) *CreateDashboardSourceUploadResponseBody {
	s.FormFields = v
	return s
}

func (s *CreateDashboardSourceUploadResponseBody) SetRequestId(v string) *CreateDashboardSourceUploadResponseBody {
	s.RequestId = &v
	return s
}

func (s *CreateDashboardSourceUploadResponseBody) SetUploadId(v string) *CreateDashboardSourceUploadResponseBody {
	s.UploadId = &v
	return s
}

func (s *CreateDashboardSourceUploadResponseBody) SetUploadUrl(v string) *CreateDashboardSourceUploadResponseBody {
	s.UploadUrl = &v
	return s
}

func (s *CreateDashboardSourceUploadResponseBody) Validate() error {
	return dara.Validate(s)
}
