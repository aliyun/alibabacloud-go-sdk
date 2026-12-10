// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetAutoMvUtilityByProjectRequest interface {
	dara.Model
	String() string
	GoString() string
	SetFrom(v string) *GetAutoMvUtilityByProjectRequest
	GetFrom() *string
	SetTo(v string) *GetAutoMvUtilityByProjectRequest
	GetTo() *string
}

type GetAutoMvUtilityByProjectRequest struct {
	// The start date of the statistical period in the yyyyMMdd format. This date is inclusive.
	//
	// This parameter is required.
	//
	// example:
	//
	// 20260101
	From *string `json:"from,omitempty" xml:"from,omitempty"`
	// The end date of the statistical period in the yyyyMMdd format. This date is inclusive and must not be earlier than from.
	//
	// This parameter is required.
	//
	// example:
	//
	// 20260107
	To *string `json:"to,omitempty" xml:"to,omitempty"`
}

func (s GetAutoMvUtilityByProjectRequest) String() string {
	return dara.Prettify(s)
}

func (s GetAutoMvUtilityByProjectRequest) GoString() string {
	return s.String()
}

func (s *GetAutoMvUtilityByProjectRequest) GetFrom() *string {
	return s.From
}

func (s *GetAutoMvUtilityByProjectRequest) GetTo() *string {
	return s.To
}

func (s *GetAutoMvUtilityByProjectRequest) SetFrom(v string) *GetAutoMvUtilityByProjectRequest {
	s.From = &v
	return s
}

func (s *GetAutoMvUtilityByProjectRequest) SetTo(v string) *GetAutoMvUtilityByProjectRequest {
	s.To = &v
	return s
}

func (s *GetAutoMvUtilityByProjectRequest) Validate() error {
	return dara.Validate(s)
}
