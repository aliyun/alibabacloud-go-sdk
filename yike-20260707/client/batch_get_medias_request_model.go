// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iBatchGetMediasRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAuthTimeout(v int64) *BatchGetMediasRequest
	GetAuthTimeout() *int64
	SetBizConfig(v string) *BatchGetMediasRequest
	GetBizConfig() *string
	SetIsPublicAsset(v bool) *BatchGetMediasRequest
	GetIsPublicAsset() *bool
	SetMediaIds(v string) *BatchGetMediasRequest
	GetMediaIds() *string
	SetProjectId(v string) *BatchGetMediasRequest
	GetProjectId() *string
	SetReferenceIds(v string) *BatchGetMediasRequest
	GetReferenceIds() *string
	SetReturnDynamicMeta(v bool) *BatchGetMediasRequest
	GetReturnDynamicMeta() *bool
}

type BatchGetMediasRequest struct {
	// The validity period of the authenticated file access URL. Unit: seconds.
	//
	// example:
	//
	// 3600
	AuthTimeout *int64 `json:"AuthTimeout,omitempty" xml:"AuthTimeout,omitempty"`
	// The business configurations in JSON string format.
	//
	// example:
	//
	// {"test":"codex"}
	BizConfig *string `json:"BizConfig,omitempty" xml:"BizConfig,omitempty"`
	// Specifies whether to query public media assets.
	//
	// example:
	//
	// false
	IsPublicAsset *bool `json:"IsPublicAsset,omitempty" xml:"IsPublicAsset,omitempty"`
	// The IDs of all media assets to be queried, separated by commas.
	//
	// example:
	//
	// ******b48fb04483915d4f2cd8******,******c48fb37407365d4f2cd8******
	MediaIds *string `json:"MediaIds,omitempty" xml:"MediaIds,omitempty"`
	// The project ID, used to filter media assets under a specified project. If both ProjectId and ProductionId in BizConfig are specified, ProjectId takes precedence.
	//
	// example:
	//
	// pd_123456
	ProjectId *string `json:"ProjectId,omitempty" xml:"ProjectId,omitempty"`
	// The custom unique identifiers defined by the customer.
	//
	// example:
	//
	// md435****36754,md435****34138
	ReferenceIds *string `json:"ReferenceIds,omitempty" xml:"ReferenceIds,omitempty"`
	// Specifies whether to return dynamic metadata.
	ReturnDynamicMeta *bool `json:"ReturnDynamicMeta,omitempty" xml:"ReturnDynamicMeta,omitempty"`
}

func (s BatchGetMediasRequest) String() string {
	return dara.Prettify(s)
}

func (s BatchGetMediasRequest) GoString() string {
	return s.String()
}

func (s *BatchGetMediasRequest) GetAuthTimeout() *int64 {
	return s.AuthTimeout
}

func (s *BatchGetMediasRequest) GetBizConfig() *string {
	return s.BizConfig
}

func (s *BatchGetMediasRequest) GetIsPublicAsset() *bool {
	return s.IsPublicAsset
}

func (s *BatchGetMediasRequest) GetMediaIds() *string {
	return s.MediaIds
}

func (s *BatchGetMediasRequest) GetProjectId() *string {
	return s.ProjectId
}

func (s *BatchGetMediasRequest) GetReferenceIds() *string {
	return s.ReferenceIds
}

func (s *BatchGetMediasRequest) GetReturnDynamicMeta() *bool {
	return s.ReturnDynamicMeta
}

func (s *BatchGetMediasRequest) SetAuthTimeout(v int64) *BatchGetMediasRequest {
	s.AuthTimeout = &v
	return s
}

func (s *BatchGetMediasRequest) SetBizConfig(v string) *BatchGetMediasRequest {
	s.BizConfig = &v
	return s
}

func (s *BatchGetMediasRequest) SetIsPublicAsset(v bool) *BatchGetMediasRequest {
	s.IsPublicAsset = &v
	return s
}

func (s *BatchGetMediasRequest) SetMediaIds(v string) *BatchGetMediasRequest {
	s.MediaIds = &v
	return s
}

func (s *BatchGetMediasRequest) SetProjectId(v string) *BatchGetMediasRequest {
	s.ProjectId = &v
	return s
}

func (s *BatchGetMediasRequest) SetReferenceIds(v string) *BatchGetMediasRequest {
	s.ReferenceIds = &v
	return s
}

func (s *BatchGetMediasRequest) SetReturnDynamicMeta(v bool) *BatchGetMediasRequest {
	s.ReturnDynamicMeta = &v
	return s
}

func (s *BatchGetMediasRequest) Validate() error {
	return dara.Validate(s)
}
