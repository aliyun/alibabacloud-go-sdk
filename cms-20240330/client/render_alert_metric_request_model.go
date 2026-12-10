// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRenderAlertMetricRequest interface {
	dara.Model
	String() string
	GoString() string
	SetFilterValues(v []*AlertRuleAlertMetricInputFilterValue) *RenderAlertMetricRequest
	GetFilterValues() []*AlertRuleAlertMetricInputFilterValue
	SetParamValues(v []*AlertRuleAlertMetricInputParamValue) *RenderAlertMetricRequest
	GetParamValues() []*AlertRuleAlertMetricInputParamValue
}

type RenderAlertMetricRequest struct {
	// The filter condition values.
	FilterValues []*AlertRuleAlertMetricInputFilterValue `json:"filterValues,omitempty" xml:"filterValues,omitempty" type:"Repeated"`
	// The actual values of the parameters. This parameter is required if user input is involved, such as INPUT_PARAM or SELECT_PARAM types. Read-only text parameters of the TEXT_PARAM type do not need to be provided.
	ParamValues []*AlertRuleAlertMetricInputParamValue `json:"paramValues,omitempty" xml:"paramValues,omitempty" type:"Repeated"`
}

func (s RenderAlertMetricRequest) String() string {
	return dara.Prettify(s)
}

func (s RenderAlertMetricRequest) GoString() string {
	return s.String()
}

func (s *RenderAlertMetricRequest) GetFilterValues() []*AlertRuleAlertMetricInputFilterValue {
	return s.FilterValues
}

func (s *RenderAlertMetricRequest) GetParamValues() []*AlertRuleAlertMetricInputParamValue {
	return s.ParamValues
}

func (s *RenderAlertMetricRequest) SetFilterValues(v []*AlertRuleAlertMetricInputFilterValue) *RenderAlertMetricRequest {
	s.FilterValues = v
	return s
}

func (s *RenderAlertMetricRequest) SetParamValues(v []*AlertRuleAlertMetricInputParamValue) *RenderAlertMetricRequest {
	s.ParamValues = v
	return s
}

func (s *RenderAlertMetricRequest) Validate() error {
	if s.FilterValues != nil {
		for _, item := range s.FilterValues {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.ParamValues != nil {
		for _, item := range s.ParamValues {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}
