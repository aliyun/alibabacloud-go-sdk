// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListEventLabelCacheValuesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetKey(v string) *ListEventLabelCacheValuesRequest
	GetKey() *string
	SetMaxResults(v int32) *ListEventLabelCacheValuesRequest
	GetMaxResults() *int32
	SetValue(v string) *ListEventLabelCacheValuesRequest
	GetValue() *string
	SetWorkspace(v string) *ListEventLabelCacheValuesRequest
	GetWorkspace() *string
}

type ListEventLabelCacheValuesRequest struct {
	// The tag key.
	//
	// This parameter is required.
	//
	// example:
	//
	// instanceId
	Key *string `json:"key,omitempty" xml:"key,omitempty"`
	// The maximum number of results to return.
	//
	// example:
	//
	// 10
	MaxResults *int32 `json:"maxResults,omitempty" xml:"maxResults,omitempty"`
	// The value to match.
	//
	// example:
	//
	// i-123
	Value *string `json:"value,omitempty" xml:"value,omitempty"`
	// The workspace.
	//
	// example:
	//
	// workspace-test
	Workspace *string `json:"workspace,omitempty" xml:"workspace,omitempty"`
}

func (s ListEventLabelCacheValuesRequest) String() string {
	return dara.Prettify(s)
}

func (s ListEventLabelCacheValuesRequest) GoString() string {
	return s.String()
}

func (s *ListEventLabelCacheValuesRequest) GetKey() *string {
	return s.Key
}

func (s *ListEventLabelCacheValuesRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListEventLabelCacheValuesRequest) GetValue() *string {
	return s.Value
}

func (s *ListEventLabelCacheValuesRequest) GetWorkspace() *string {
	return s.Workspace
}

func (s *ListEventLabelCacheValuesRequest) SetKey(v string) *ListEventLabelCacheValuesRequest {
	s.Key = &v
	return s
}

func (s *ListEventLabelCacheValuesRequest) SetMaxResults(v int32) *ListEventLabelCacheValuesRequest {
	s.MaxResults = &v
	return s
}

func (s *ListEventLabelCacheValuesRequest) SetValue(v string) *ListEventLabelCacheValuesRequest {
	s.Value = &v
	return s
}

func (s *ListEventLabelCacheValuesRequest) SetWorkspace(v string) *ListEventLabelCacheValuesRequest {
	s.Workspace = &v
	return s
}

func (s *ListEventLabelCacheValuesRequest) Validate() error {
	return dara.Validate(s)
}
