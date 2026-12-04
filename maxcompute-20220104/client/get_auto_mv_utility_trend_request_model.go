// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetAutoMvUtilityTrendRequest interface {
	dara.Model
	String() string
	GoString() string
	SetFrom(v string) *GetAutoMvUtilityTrendRequest
	GetFrom() *string
	SetIsAccumulate(v bool) *GetAutoMvUtilityTrendRequest
	GetIsAccumulate() *bool
	SetTo(v string) *GetAutoMvUtilityTrendRequest
	GetTo() *string
	SetType(v string) *GetAutoMvUtilityTrendRequest
	GetType() *string
}

type GetAutoMvUtilityTrendRequest struct {
	// The start date of the statistical period in yyyyMMdd format. The specified date is included.
	//
	// This parameter is required.
	//
	// example:
	//
	// 20260101
	From *string `json:"from,omitempty" xml:"from,omitempty"`
	// Specifies whether to display cumulative metrics. Daily values are always returned for costStorage. Default value: false.
	IsAccumulate *bool `json:"isAccumulate,omitempty" xml:"isAccumulate,omitempty"`
	// The end date of the statistical period in yyyyMMdd format. The specified date is included and must not be earlier than from.
	//
	// This parameter is required.
	//
	// example:
	//
	// 20260107
	To *string `json:"to,omitempty" xml:"to,omitempty"`
	// The trend metric. Valid values:
	//
	// - count: the number of hits.
	//
	// - savedCu: the saved compute units (CUs).
	//
	// - savedCalculation: the saved computation volume.
	//
	// - savedTime: the saved duration.
	//
	// - costStorage: the occupied storage capacity.
	//
	// - savedBill: the saved computation costs.
	//
	// Default value: count.
	//
	// example:
	//
	// count
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
}

func (s GetAutoMvUtilityTrendRequest) String() string {
	return dara.Prettify(s)
}

func (s GetAutoMvUtilityTrendRequest) GoString() string {
	return s.String()
}

func (s *GetAutoMvUtilityTrendRequest) GetFrom() *string {
	return s.From
}

func (s *GetAutoMvUtilityTrendRequest) GetIsAccumulate() *bool {
	return s.IsAccumulate
}

func (s *GetAutoMvUtilityTrendRequest) GetTo() *string {
	return s.To
}

func (s *GetAutoMvUtilityTrendRequest) GetType() *string {
	return s.Type
}

func (s *GetAutoMvUtilityTrendRequest) SetFrom(v string) *GetAutoMvUtilityTrendRequest {
	s.From = &v
	return s
}

func (s *GetAutoMvUtilityTrendRequest) SetIsAccumulate(v bool) *GetAutoMvUtilityTrendRequest {
	s.IsAccumulate = &v
	return s
}

func (s *GetAutoMvUtilityTrendRequest) SetTo(v string) *GetAutoMvUtilityTrendRequest {
	s.To = &v
	return s
}

func (s *GetAutoMvUtilityTrendRequest) SetType(v string) *GetAutoMvUtilityTrendRequest {
	s.Type = &v
	return s
}

func (s *GetAutoMvUtilityTrendRequest) Validate() error {
	return dara.Validate(s)
}
