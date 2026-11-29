// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetAuditConversionSourceResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetId(v string) *GetAuditConversionSourceResponseBody
	GetId() *string
	SetSelected(v bool) *GetAuditConversionSourceResponseBody
	GetSelected() *bool
}

type GetAuditConversionSourceResponseBody struct {
	// The normalized ID of the transformation object.
	//
	// This parameter is required.
	//
	// example:
	//
	// cluster-A
	Id *string `json:"id,omitempty" xml:"id,omitempty"`
	// Indicates whether the object is selected for the transformation list of the current type. Valid values:
	//
	// - true: The object is selected.
	//
	// - false: The object is not selected. This value is also returned when no audit configuration exists. It does not indicate whether the object is online or the task is healthy.
	//
	// This parameter is required.
	//
	// example:
	//
	// true
	Selected *bool `json:"selected,omitempty" xml:"selected,omitempty"`
}

func (s GetAuditConversionSourceResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetAuditConversionSourceResponseBody) GoString() string {
	return s.String()
}

func (s *GetAuditConversionSourceResponseBody) GetId() *string {
	return s.Id
}

func (s *GetAuditConversionSourceResponseBody) GetSelected() *bool {
	return s.Selected
}

func (s *GetAuditConversionSourceResponseBody) SetId(v string) *GetAuditConversionSourceResponseBody {
	s.Id = &v
	return s
}

func (s *GetAuditConversionSourceResponseBody) SetSelected(v bool) *GetAuditConversionSourceResponseBody {
	s.Selected = &v
	return s
}

func (s *GetAuditConversionSourceResponseBody) Validate() error {
	return dara.Validate(s)
}
