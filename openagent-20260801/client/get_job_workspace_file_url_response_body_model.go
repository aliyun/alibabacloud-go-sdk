// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetJobWorkspaceFileUrlResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *GetJobWorkspaceFileUrlResponseBodyData) *GetJobWorkspaceFileUrlResponseBody
	GetData() *GetJobWorkspaceFileUrlResponseBodyData
	SetRequestId(v string) *GetJobWorkspaceFileUrlResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *GetJobWorkspaceFileUrlResponseBody
	GetSuccess() *bool
}

type GetJobWorkspaceFileUrlResponseBody struct {
	// The download link information for the scheduled job artifact file.
	//
	// This parameter is required.
	//
	// example:
	//
	// {"path":"output/report.md","downloadUrl":"https://example-bucket.oss-cn-hangzhou.aliyuncs.com/output/report.md?OSSAccessKeyId=TMP.example&Expires=1767226500&Signature=exampleSig","expiresAt":"2026-01-01T00:15:00Z"}
	Data *GetJobWorkspaceFileUrlResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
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
	//
	// example:
	//
	// true
	Success *bool `json:"success,omitempty" xml:"success,omitempty"`
}

func (s GetJobWorkspaceFileUrlResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetJobWorkspaceFileUrlResponseBody) GoString() string {
	return s.String()
}

func (s *GetJobWorkspaceFileUrlResponseBody) GetData() *GetJobWorkspaceFileUrlResponseBodyData {
	return s.Data
}

func (s *GetJobWorkspaceFileUrlResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetJobWorkspaceFileUrlResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *GetJobWorkspaceFileUrlResponseBody) SetData(v *GetJobWorkspaceFileUrlResponseBodyData) *GetJobWorkspaceFileUrlResponseBody {
	s.Data = v
	return s
}

func (s *GetJobWorkspaceFileUrlResponseBody) SetRequestId(v string) *GetJobWorkspaceFileUrlResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetJobWorkspaceFileUrlResponseBody) SetSuccess(v bool) *GetJobWorkspaceFileUrlResponseBody {
	s.Success = &v
	return s
}

func (s *GetJobWorkspaceFileUrlResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetJobWorkspaceFileUrlResponseBodyData struct {
	// The temporary HTTPS download URL of the file. You can use an HTTP GET request to download the file content.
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

func (s GetJobWorkspaceFileUrlResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s GetJobWorkspaceFileUrlResponseBodyData) GoString() string {
	return s.String()
}

func (s *GetJobWorkspaceFileUrlResponseBodyData) GetDownloadUrl() *string {
	return s.DownloadUrl
}

func (s *GetJobWorkspaceFileUrlResponseBodyData) GetExpiresAt() *string {
	return s.ExpiresAt
}

func (s *GetJobWorkspaceFileUrlResponseBodyData) GetPath() *string {
	return s.Path
}

func (s *GetJobWorkspaceFileUrlResponseBodyData) SetDownloadUrl(v string) *GetJobWorkspaceFileUrlResponseBodyData {
	s.DownloadUrl = &v
	return s
}

func (s *GetJobWorkspaceFileUrlResponseBodyData) SetExpiresAt(v string) *GetJobWorkspaceFileUrlResponseBodyData {
	s.ExpiresAt = &v
	return s
}

func (s *GetJobWorkspaceFileUrlResponseBodyData) SetPath(v string) *GetJobWorkspaceFileUrlResponseBodyData {
	s.Path = &v
	return s
}

func (s *GetJobWorkspaceFileUrlResponseBodyData) Validate() error {
	return dara.Validate(s)
}
