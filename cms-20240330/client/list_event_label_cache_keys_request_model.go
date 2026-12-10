// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListEventLabelCacheKeysRequest interface {
	dara.Model
	String() string
	GoString() string
	SetKey(v string) *ListEventLabelCacheKeysRequest
	GetKey() *string
	SetMaxResults(v int32) *ListEventLabelCacheKeysRequest
	GetMaxResults() *int32
	SetWorkspace(v string) *ListEventLabelCacheKeysRequest
	GetWorkspace() *string
}

type ListEventLabelCacheKeysRequest struct {
	// The tag key.
	//
	// example:
	//
	// instanceId
	Key *string `json:"key,omitempty" xml:"key,omitempty"`
	// The maximum number of results to return per page.
	//
	// example:
	//
	// 100
	MaxResults *int32 `json:"maxResults,omitempty" xml:"maxResults,omitempty"`
	// The workspace.
	//
	// example:
	//
	// workspace-test
	Workspace *string `json:"workspace,omitempty" xml:"workspace,omitempty"`
}

func (s ListEventLabelCacheKeysRequest) String() string {
	return dara.Prettify(s)
}

func (s ListEventLabelCacheKeysRequest) GoString() string {
	return s.String()
}

func (s *ListEventLabelCacheKeysRequest) GetKey() *string {
	return s.Key
}

func (s *ListEventLabelCacheKeysRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListEventLabelCacheKeysRequest) GetWorkspace() *string {
	return s.Workspace
}

func (s *ListEventLabelCacheKeysRequest) SetKey(v string) *ListEventLabelCacheKeysRequest {
	s.Key = &v
	return s
}

func (s *ListEventLabelCacheKeysRequest) SetMaxResults(v int32) *ListEventLabelCacheKeysRequest {
	s.MaxResults = &v
	return s
}

func (s *ListEventLabelCacheKeysRequest) SetWorkspace(v string) *ListEventLabelCacheKeysRequest {
	s.Workspace = &v
	return s
}

func (s *ListEventLabelCacheKeysRequest) Validate() error {
	return dara.Validate(s)
}
