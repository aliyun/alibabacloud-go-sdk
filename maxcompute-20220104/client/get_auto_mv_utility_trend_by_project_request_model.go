// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetAutoMvUtilityTrendByProjectRequest interface {
	dara.Model
	String() string
	GoString() string
	SetFrom(v string) *GetAutoMvUtilityTrendByProjectRequest
	GetFrom() *string
	SetIsAccumulate(v bool) *GetAutoMvUtilityTrendByProjectRequest
	GetIsAccumulate() *bool
	SetTo(v string) *GetAutoMvUtilityTrendByProjectRequest
	GetTo() *string
	SetType(v string) *GetAutoMvUtilityTrendByProjectRequest
	GetType() *string
}

type GetAutoMvUtilityTrendByProjectRequest struct {
	// The start date of the statistical period in yyyyMMdd format, inclusive.
	//
	// This parameter is required.
	//
	// example:
	//
	// 20260101
	From *string `json:"from,omitempty" xml:"from,omitempty"`
	// Specifies whether to display cumulative metrics. For costStorage, daily values are always returned.
	//
	// This parameter is required.
	IsAccumulate *bool `json:"isAccumulate,omitempty" xml:"isAccumulate,omitempty"`
	// The end date of the statistical period in yyyyMMdd format, inclusive. This date cannot be earlier than the value of from.
	//
	// This parameter is required.
	//
	// example:
	//
	// 20260107
	To *string `json:"to,omitempty" xml:"to,omitempty"`
	// The trend metric. Valid values: count: the number of hits. savedCu: the saved CUs. savedCalculation: the saved compute volume. savedTime: the saved duration. costStorage: the occupied storage capacity. savedBill: the saved compute costs.
	//
	// This parameter is required.
	//
	// example:
	//
	// count
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
}

func (s GetAutoMvUtilityTrendByProjectRequest) String() string {
	return dara.Prettify(s)
}

func (s GetAutoMvUtilityTrendByProjectRequest) GoString() string {
	return s.String()
}

func (s *GetAutoMvUtilityTrendByProjectRequest) GetFrom() *string {
	return s.From
}

func (s *GetAutoMvUtilityTrendByProjectRequest) GetIsAccumulate() *bool {
	return s.IsAccumulate
}

func (s *GetAutoMvUtilityTrendByProjectRequest) GetTo() *string {
	return s.To
}

func (s *GetAutoMvUtilityTrendByProjectRequest) GetType() *string {
	return s.Type
}

func (s *GetAutoMvUtilityTrendByProjectRequest) SetFrom(v string) *GetAutoMvUtilityTrendByProjectRequest {
	s.From = &v
	return s
}

func (s *GetAutoMvUtilityTrendByProjectRequest) SetIsAccumulate(v bool) *GetAutoMvUtilityTrendByProjectRequest {
	s.IsAccumulate = &v
	return s
}

func (s *GetAutoMvUtilityTrendByProjectRequest) SetTo(v string) *GetAutoMvUtilityTrendByProjectRequest {
	s.To = &v
	return s
}

func (s *GetAutoMvUtilityTrendByProjectRequest) SetType(v string) *GetAutoMvUtilityTrendByProjectRequest {
	s.Type = &v
	return s
}

func (s *GetAutoMvUtilityTrendByProjectRequest) Validate() error {
	return dara.Validate(s)
}
