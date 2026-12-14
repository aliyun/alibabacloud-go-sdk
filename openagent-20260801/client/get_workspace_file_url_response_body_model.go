// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetWorkspaceFileUrlResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *GetWorkspaceFileUrlResponseBodyData) *GetWorkspaceFileUrlResponseBody
	GetData() *GetWorkspaceFileUrlResponseBodyData
	SetRequestId(v string) *GetWorkspaceFileUrlResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *GetWorkspaceFileUrlResponseBody
	GetSuccess() *bool
}

type GetWorkspaceFileUrlResponseBody struct {
	// The download link information for the session workspace file.
	//
	// This parameter is required.
	Data *GetWorkspaceFileUrlResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	// The request ID, which is used to locate and troubleshoot issues.
	//
	// This parameter is required.
	//
	// example:
	//
	// 00000000-0000-4000-8000-000000000001
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// Indicates whether the request is successful. A value of true indicates success.
	//
	// This parameter is required.
	Success *bool `json:"success,omitempty" xml:"success,omitempty"`
}

func (s GetWorkspaceFileUrlResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetWorkspaceFileUrlResponseBody) GoString() string {
	return s.String()
}

func (s *GetWorkspaceFileUrlResponseBody) GetData() *GetWorkspaceFileUrlResponseBodyData {
	return s.Data
}

func (s *GetWorkspaceFileUrlResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetWorkspaceFileUrlResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *GetWorkspaceFileUrlResponseBody) SetData(v *GetWorkspaceFileUrlResponseBodyData) *GetWorkspaceFileUrlResponseBody {
	s.Data = v
	return s
}

func (s *GetWorkspaceFileUrlResponseBody) SetRequestId(v string) *GetWorkspaceFileUrlResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetWorkspaceFileUrlResponseBody) SetSuccess(v bool) *GetWorkspaceFileUrlResponseBody {
	s.Success = &v
	return s
}

func (s *GetWorkspaceFileUrlResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetWorkspaceFileUrlResponseBodyData struct {
	// The temporary HTTPS download URL for the file. You can use an HTTP GET request to download the file content.
	//
	// This parameter is required.
	//
	// example:
	//
	// https://example-bucket.oss-cn-hangzhou.aliyuncs.com/output/report.md?OSSAccessKeyId=TMP.example&Expires=1767226500&Signature=exampleSig
	DownloadUrl *string `json:"downloadUrl,omitempty" xml:"downloadUrl,omitempty"`
	// The expiration time of the credential or download link, in ISO 8601 format (UTC).
	//
	// This parameter is required.
	//
	// example:
	//
	// 2026-01-01T00:15:00Z
	ExpiresAt *string `json:"expiresAt,omitempty" xml:"expiresAt,omitempty"`
	// The relative path of the file in the workspace.
	//
	// This parameter is required.
	//
	// example:
	//
	// output/report.md
	Path *string `json:"path,omitempty" xml:"path,omitempty"`
}

func (s GetWorkspaceFileUrlResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s GetWorkspaceFileUrlResponseBodyData) GoString() string {
	return s.String()
}

func (s *GetWorkspaceFileUrlResponseBodyData) GetDownloadUrl() *string {
	return s.DownloadUrl
}

func (s *GetWorkspaceFileUrlResponseBodyData) GetExpiresAt() *string {
	return s.ExpiresAt
}

func (s *GetWorkspaceFileUrlResponseBodyData) GetPath() *string {
	return s.Path
}

func (s *GetWorkspaceFileUrlResponseBodyData) SetDownloadUrl(v string) *GetWorkspaceFileUrlResponseBodyData {
	s.DownloadUrl = &v
	return s
}

func (s *GetWorkspaceFileUrlResponseBodyData) SetExpiresAt(v string) *GetWorkspaceFileUrlResponseBodyData {
	s.ExpiresAt = &v
	return s
}

func (s *GetWorkspaceFileUrlResponseBodyData) SetPath(v string) *GetWorkspaceFileUrlResponseBodyData {
	s.Path = &v
	return s
}

func (s *GetWorkspaceFileUrlResponseBodyData) Validate() error {
	return dara.Validate(s)
}
