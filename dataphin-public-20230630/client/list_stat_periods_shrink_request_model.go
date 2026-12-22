// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListStatPeriodsShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetOpTenantId(v int64) *ListStatPeriodsShrinkRequest
	GetOpTenantId() *int64
	SetOpUserId(v string) *ListStatPeriodsShrinkRequest
	GetOpUserId() *string
	SetQueryShrink(v string) *ListStatPeriodsShrinkRequest
	GetQueryShrink() *string
}

type ListStatPeriodsShrinkRequest struct {
	// The tenant ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// 30001011
	OpTenantId *int64 `json:"OpTenantId,omitempty" xml:"OpTenantId,omitempty"`
	// The ID of the operator.
	//
	// example:
	//
	// 30001011
	OpUserId *string `json:"OpUserId,omitempty" xml:"OpUserId,omitempty"`
	// Optional. The pagination and filtering conditions in JSON format. If omitted, the first page is queried with 20 entries per page. Example: {"Keyword":"Last 1 day","Page":1,"PageSize":20}.
	QueryShrink *string `json:"Query,omitempty" xml:"Query,omitempty"`
}

func (s ListStatPeriodsShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s ListStatPeriodsShrinkRequest) GoString() string {
	return s.String()
}

func (s *ListStatPeriodsShrinkRequest) GetOpTenantId() *int64 {
	return s.OpTenantId
}

func (s *ListStatPeriodsShrinkRequest) GetOpUserId() *string {
	return s.OpUserId
}

func (s *ListStatPeriodsShrinkRequest) GetQueryShrink() *string {
	return s.QueryShrink
}

func (s *ListStatPeriodsShrinkRequest) SetOpTenantId(v int64) *ListStatPeriodsShrinkRequest {
	s.OpTenantId = &v
	return s
}

func (s *ListStatPeriodsShrinkRequest) SetOpUserId(v string) *ListStatPeriodsShrinkRequest {
	s.OpUserId = &v
	return s
}

func (s *ListStatPeriodsShrinkRequest) SetQueryShrink(v string) *ListStatPeriodsShrinkRequest {
	s.QueryShrink = &v
	return s
}

func (s *ListStatPeriodsShrinkRequest) Validate() error {
	return dara.Validate(s)
}
