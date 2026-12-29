// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetMediaRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAuthTimeout(v int64) *GetMediaRequest
	GetAuthTimeout() *int64
	SetBizConfig(v string) *GetMediaRequest
	GetBizConfig() *string
	SetInputURL(v string) *GetMediaRequest
	GetInputURL() *string
	SetIsPublicAsset(v bool) *GetMediaRequest
	GetIsPublicAsset() *bool
	SetMediaId(v string) *GetMediaRequest
	GetMediaId() *string
	SetProjectId(v string) *GetMediaRequest
	GetProjectId() *string
	SetReferenceId(v string) *GetMediaRequest
	GetReferenceId() *string
}

type GetMediaRequest struct {
	// Specifies the validity period, in seconds, of the file URL that requires authentication for access.
	//
	// example:
	//
	// 3600
	AuthTimeout *int64 `json:"AuthTimeout,omitempty" xml:"AuthTimeout,omitempty"`
	// The business configuration, which is a JSON string.
	//
	// example:
	//
	// {"UrlType":"raw"}
	BizConfig *string `json:"BizConfig,omitempty" xml:"BizConfig,omitempty"`
	// This parameter is currently unavailable.
	//
	// example:
	//
	// https://example-bucket.oss-cn-shanghai.aliyuncs.com/example.mp4
	InputURL *string `json:"InputURL,omitempty" xml:"InputURL,omitempty"`
	// Specifies whether to query public media assets.
	//
	// example:
	//
	// false
	IsPublicAsset *bool `json:"IsPublicAsset,omitempty" xml:"IsPublicAsset,omitempty"`
	// The media asset ID. If specified, the system queries based on this ID and verifies whether it is a valid MediaId.
	//
	// example:
	//
	// ****20b48fb04483915d4f2cd8ac****
	MediaId *string `json:"MediaId,omitempty" xml:"MediaId,omitempty"`
	// The project ID, used to filter media assets under a specified project. If both this parameter and ProductionId in BizConfig are specified, ProjectId takes precedence.
	//
	// example:
	//
	// pd_123456
	ProjectId *string `json:"ProjectId,omitempty" xml:"ProjectId,omitempty"`
	// The custom unique identifier.
	//
	// example:
	//
	// md435****36754
	ReferenceId *string `json:"ReferenceId,omitempty" xml:"ReferenceId,omitempty"`
}

func (s GetMediaRequest) String() string {
	return dara.Prettify(s)
}

func (s GetMediaRequest) GoString() string {
	return s.String()
}

func (s *GetMediaRequest) GetAuthTimeout() *int64 {
	return s.AuthTimeout
}

func (s *GetMediaRequest) GetBizConfig() *string {
	return s.BizConfig
}

func (s *GetMediaRequest) GetInputURL() *string {
	return s.InputURL
}

func (s *GetMediaRequest) GetIsPublicAsset() *bool {
	return s.IsPublicAsset
}

func (s *GetMediaRequest) GetMediaId() *string {
	return s.MediaId
}

func (s *GetMediaRequest) GetProjectId() *string {
	return s.ProjectId
}

func (s *GetMediaRequest) GetReferenceId() *string {
	return s.ReferenceId
}

func (s *GetMediaRequest) SetAuthTimeout(v int64) *GetMediaRequest {
	s.AuthTimeout = &v
	return s
}

func (s *GetMediaRequest) SetBizConfig(v string) *GetMediaRequest {
	s.BizConfig = &v
	return s
}

func (s *GetMediaRequest) SetInputURL(v string) *GetMediaRequest {
	s.InputURL = &v
	return s
}

func (s *GetMediaRequest) SetIsPublicAsset(v bool) *GetMediaRequest {
	s.IsPublicAsset = &v
	return s
}

func (s *GetMediaRequest) SetMediaId(v string) *GetMediaRequest {
	s.MediaId = &v
	return s
}

func (s *GetMediaRequest) SetProjectId(v string) *GetMediaRequest {
	s.ProjectId = &v
	return s
}

func (s *GetMediaRequest) SetReferenceId(v string) *GetMediaRequest {
	s.ReferenceId = &v
	return s
}

func (s *GetMediaRequest) Validate() error {
	return dara.Validate(s)
}
