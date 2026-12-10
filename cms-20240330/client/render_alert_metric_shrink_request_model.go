// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRenderAlertMetricShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetFilterValuesShrink(v string) *RenderAlertMetricShrinkRequest
	GetFilterValuesShrink() *string
	SetParamValuesShrink(v string) *RenderAlertMetricShrinkRequest
	GetParamValuesShrink() *string
}

type RenderAlertMetricShrinkRequest struct {
	// The filter condition values.
	FilterValuesShrink *string `json:"filterValues,omitempty" xml:"filterValues,omitempty"`
	// The actual values of the parameters. This parameter is required if user input is involved, such as INPUT_PARAM or SELECT_PARAM types. Read-only text parameters of the TEXT_PARAM type do not need to be provided.
	ParamValuesShrink *string `json:"paramValues,omitempty" xml:"paramValues,omitempty"`
}

func (s RenderAlertMetricShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s RenderAlertMetricShrinkRequest) GoString() string {
	return s.String()
}

func (s *RenderAlertMetricShrinkRequest) GetFilterValuesShrink() *string {
	return s.FilterValuesShrink
}

func (s *RenderAlertMetricShrinkRequest) GetParamValuesShrink() *string {
	return s.ParamValuesShrink
}

func (s *RenderAlertMetricShrinkRequest) SetFilterValuesShrink(v string) *RenderAlertMetricShrinkRequest {
	s.FilterValuesShrink = &v
	return s
}

func (s *RenderAlertMetricShrinkRequest) SetParamValuesShrink(v string) *RenderAlertMetricShrinkRequest {
	s.ParamValuesShrink = &v
	return s
}

func (s *RenderAlertMetricShrinkRequest) Validate() error {
	return dara.Validate(s)
}
