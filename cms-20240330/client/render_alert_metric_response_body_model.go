// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRenderAlertMetricResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAlertMetricId(v string) *RenderAlertMetricResponseBody
	GetAlertMetricId() *string
	SetExpr(v string) *RenderAlertMetricResponseBody
	GetExpr() *string
	SetRequestId(v string) *RenderAlertMetricResponseBody
	GetRequestId() *string
}

type RenderAlertMetricResponseBody struct {
	// The input metric ID used to confirm the request source.
	//
	// example:
	//
	// metric-group-123
	AlertMetricId *string `json:"alertMetricId,omitempty" xml:"alertMetricId,omitempty"`
	// The rendered complete query expression that can be directly executed.
	//
	// example:
	//
	// avg(container_cpu_usage_seconds_total{instance="i-abc123", region="cn-hangzhou"}) by (pod)
	Expr *string `json:"expr,omitempty" xml:"expr,omitempty"`
	// The unique ID of the request.
	//
	// example:
	//
	// 0CEC5375-C554-562B-A65F-*****
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s RenderAlertMetricResponseBody) String() string {
	return dara.Prettify(s)
}

func (s RenderAlertMetricResponseBody) GoString() string {
	return s.String()
}

func (s *RenderAlertMetricResponseBody) GetAlertMetricId() *string {
	return s.AlertMetricId
}

func (s *RenderAlertMetricResponseBody) GetExpr() *string {
	return s.Expr
}

func (s *RenderAlertMetricResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *RenderAlertMetricResponseBody) SetAlertMetricId(v string) *RenderAlertMetricResponseBody {
	s.AlertMetricId = &v
	return s
}

func (s *RenderAlertMetricResponseBody) SetExpr(v string) *RenderAlertMetricResponseBody {
	s.Expr = &v
	return s
}

func (s *RenderAlertMetricResponseBody) SetRequestId(v string) *RenderAlertMetricResponseBody {
	s.RequestId = &v
	return s
}

func (s *RenderAlertMetricResponseBody) Validate() error {
	return dara.Validate(s)
}
