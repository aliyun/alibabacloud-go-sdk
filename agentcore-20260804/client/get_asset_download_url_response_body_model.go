// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetAssetDownloadUrlResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *GetAssetDownloadUrlResponseBody
	GetCode() *string
	SetData(v *GetAssetDownloadUrlResponseBodyData) *GetAssetDownloadUrlResponseBody
	GetData() *GetAssetDownloadUrlResponseBodyData
	SetHttpStatusCode(v int32) *GetAssetDownloadUrlResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *GetAssetDownloadUrlResponseBody
	GetMessage() *string
	SetRequestId(v string) *GetAssetDownloadUrlResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *GetAssetDownloadUrlResponseBody
	GetSuccess() *bool
}

type GetAssetDownloadUrlResponseBody struct {
	// The stable result code.
	//
	// example:
	//
	// SUCCESS
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// The time-limited presigned GET URL and file information for the published original file. A status conflict is returned if no published result is available.
	Data *GetAssetDownloadUrlResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	// The actual HTTP status code.
	//
	// example:
	//
	// 200
	HttpStatusCode *int32 `json:"httpStatusCode,omitempty" xml:"httpStatusCode,omitempty"`
	// The description of the data masking result.
	//
	// example:
	//
	// success
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
	// The request tracking ID.
	//
	// example:
	//
	// 01A00000-0000-0000-0000-000000000001
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// Indicates whether the request is successful.
	Success *bool `json:"success,omitempty" xml:"success,omitempty"`
}

func (s GetAssetDownloadUrlResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetAssetDownloadUrlResponseBody) GoString() string {
	return s.String()
}

func (s *GetAssetDownloadUrlResponseBody) GetCode() *string {
	return s.Code
}

func (s *GetAssetDownloadUrlResponseBody) GetData() *GetAssetDownloadUrlResponseBodyData {
	return s.Data
}

func (s *GetAssetDownloadUrlResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *GetAssetDownloadUrlResponseBody) GetMessage() *string {
	return s.Message
}

func (s *GetAssetDownloadUrlResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetAssetDownloadUrlResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *GetAssetDownloadUrlResponseBody) SetCode(v string) *GetAssetDownloadUrlResponseBody {
	s.Code = &v
	return s
}

func (s *GetAssetDownloadUrlResponseBody) SetData(v *GetAssetDownloadUrlResponseBodyData) *GetAssetDownloadUrlResponseBody {
	s.Data = v
	return s
}

func (s *GetAssetDownloadUrlResponseBody) SetHttpStatusCode(v int32) *GetAssetDownloadUrlResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *GetAssetDownloadUrlResponseBody) SetMessage(v string) *GetAssetDownloadUrlResponseBody {
	s.Message = &v
	return s
}

func (s *GetAssetDownloadUrlResponseBody) SetRequestId(v string) *GetAssetDownloadUrlResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetAssetDownloadUrlResponseBody) SetSuccess(v bool) *GetAssetDownloadUrlResponseBody {
	s.Success = &v
	return s
}

func (s *GetAssetDownloadUrlResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetAssetDownloadUrlResponseBodyData struct {
	// The ID of the target asset to download.
	//
	// example:
	//
	// asset-001
	AssetId *string `json:"assetId,omitempty" xml:"assetId,omitempty"`
	// The MIME type of the published original file.
	//
	// example:
	//
	// application/pdf
	ContentType *string `json:"contentType,omitempty" xml:"contentType,omitempty"`
	// The short-term presigned GET URL authorized only for downloading the published original object. A unified OSS public endpoint is used. Long-term credentials are not returned, and the URL is not recorded in common logs.
	//
	// example:
	//
	// https://example.com/tenants/1234567890123456/workspaces/ws-001/kb/kb-001/assets/asset-001/original/upload-001/source?signature=REDACTED
	DownloadUrl *string `json:"downloadUrl,omitempty" xml:"downloadUrl,omitempty"`
	// The expiration time in ISO 8601 UTC format.
	//
	// example:
	//
	// 2026-10-27T02:15:00Z
	ExpiresAt *string `json:"expiresAt,omitempty" xml:"expiresAt,omitempty"`
	// The file name of the published original file.
	//
	// example:
	//
	// guide.pdf
	FileName *string `json:"fileName,omitempty" xml:"fileName,omitempty"`
}

func (s GetAssetDownloadUrlResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s GetAssetDownloadUrlResponseBodyData) GoString() string {
	return s.String()
}

func (s *GetAssetDownloadUrlResponseBodyData) GetAssetId() *string {
	return s.AssetId
}

func (s *GetAssetDownloadUrlResponseBodyData) GetContentType() *string {
	return s.ContentType
}

func (s *GetAssetDownloadUrlResponseBodyData) GetDownloadUrl() *string {
	return s.DownloadUrl
}

func (s *GetAssetDownloadUrlResponseBodyData) GetExpiresAt() *string {
	return s.ExpiresAt
}

func (s *GetAssetDownloadUrlResponseBodyData) GetFileName() *string {
	return s.FileName
}

func (s *GetAssetDownloadUrlResponseBodyData) SetAssetId(v string) *GetAssetDownloadUrlResponseBodyData {
	s.AssetId = &v
	return s
}

func (s *GetAssetDownloadUrlResponseBodyData) SetContentType(v string) *GetAssetDownloadUrlResponseBodyData {
	s.ContentType = &v
	return s
}

func (s *GetAssetDownloadUrlResponseBodyData) SetDownloadUrl(v string) *GetAssetDownloadUrlResponseBodyData {
	s.DownloadUrl = &v
	return s
}

func (s *GetAssetDownloadUrlResponseBodyData) SetExpiresAt(v string) *GetAssetDownloadUrlResponseBodyData {
	s.ExpiresAt = &v
	return s
}

func (s *GetAssetDownloadUrlResponseBodyData) SetFileName(v string) *GetAssetDownloadUrlResponseBodyData {
	s.FileName = &v
	return s
}

func (s *GetAssetDownloadUrlResponseBodyData) Validate() error {
	return dara.Validate(s)
}
