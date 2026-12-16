// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateAccountLabelRequest interface {
	dara.Model
	String() string
	GoString() string
	SetLabelSeries(v string) *UpdateAccountLabelRequest
	GetLabelSeries() *string
	SetLabelTypes(v []*string) *UpdateAccountLabelRequest
	GetLabelTypes() []*string
	SetOperation(v string) *UpdateAccountLabelRequest
	GetOperation() *string
}

type UpdateAccountLabelRequest struct {
	// The label series (label key). Known valid values:
	//
	// - **SasTest**: the label series for users in the public preview of Attack Surface Management.
	//
	// - **CaasmTask**: the label series for users who have run CAASM.
	//
	// The set of valid values is managed through dynamic configuration. The actual values are subject to the server.
	//
	// This parameter is required.
	//
	// example:
	//
	// SasTest
	LabelSeries *string `json:"LabelSeries,omitempty" xml:"LabelSeries,omitempty"`
	// The list of label values. This parameter is used in conjunction with LabelSeries. You can specify up to 100 values.
	//
	// This parameter is required.
	LabelTypes []*string `json:"LabelTypes,omitempty" xml:"LabelTypes,omitempty" type:"Repeated"`
	// The operation type. Valid values:
	//
	// - **create**: Creates a label.
	//
	// - **delete**: Deletes a label.
	//
	// The values are case-insensitive. Other values return an invalid parameter error.
	//
	// This parameter is required.
	//
	// example:
	//
	// create
	Operation *string `json:"Operation,omitempty" xml:"Operation,omitempty"`
}

func (s UpdateAccountLabelRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateAccountLabelRequest) GoString() string {
	return s.String()
}

func (s *UpdateAccountLabelRequest) GetLabelSeries() *string {
	return s.LabelSeries
}

func (s *UpdateAccountLabelRequest) GetLabelTypes() []*string {
	return s.LabelTypes
}

func (s *UpdateAccountLabelRequest) GetOperation() *string {
	return s.Operation
}

func (s *UpdateAccountLabelRequest) SetLabelSeries(v string) *UpdateAccountLabelRequest {
	s.LabelSeries = &v
	return s
}

func (s *UpdateAccountLabelRequest) SetLabelTypes(v []*string) *UpdateAccountLabelRequest {
	s.LabelTypes = v
	return s
}

func (s *UpdateAccountLabelRequest) SetOperation(v string) *UpdateAccountLabelRequest {
	s.Operation = &v
	return s
}

func (s *UpdateAccountLabelRequest) Validate() error {
	return dara.Validate(s)
}
