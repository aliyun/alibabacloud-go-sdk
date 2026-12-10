// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetAutoMvUtilityRequest interface {
	dara.Model
	String() string
	GoString() string
	SetFrom(v string) *GetAutoMvUtilityRequest
	GetFrom() *string
	SetTo(v string) *GetAutoMvUtilityRequest
	GetTo() *string
}

type GetAutoMvUtilityRequest struct {
	// The start date of the statistical period in yyyyMMdd format. This date is inclusive.
	//
	// This parameter is required.
	//
	// example:
	//
	// 20260101
	From *string `json:"from,omitempty" xml:"from,omitempty"`
	// The end date of the statistical period in yyyyMMdd format. This date is inclusive and must not be earlier than the value of from.
	//
	// This parameter is required.
	//
	// example:
	//
	// 20260107
	To *string `json:"to,omitempty" xml:"to,omitempty"`
}

func (s GetAutoMvUtilityRequest) String() string {
	return dara.Prettify(s)
}

func (s GetAutoMvUtilityRequest) GoString() string {
	return s.String()
}

func (s *GetAutoMvUtilityRequest) GetFrom() *string {
	return s.From
}

func (s *GetAutoMvUtilityRequest) GetTo() *string {
	return s.To
}

func (s *GetAutoMvUtilityRequest) SetFrom(v string) *GetAutoMvUtilityRequest {
	s.From = &v
	return s
}

func (s *GetAutoMvUtilityRequest) SetTo(v string) *GetAutoMvUtilityRequest {
	s.To = &v
	return s
}

func (s *GetAutoMvUtilityRequest) Validate() error {
	return dara.Validate(s)
}
