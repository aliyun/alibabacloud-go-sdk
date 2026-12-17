// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListAlertMetricGroupsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListAlertMetricGroupsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListAlertMetricGroupsResponse
	GetStatusCode() *int32
	SetBody(v *ListAlertMetricGroupsResponseBody) *ListAlertMetricGroupsResponse
	GetBody() *ListAlertMetricGroupsResponseBody
}

type ListAlertMetricGroupsResponse struct {
	Headers    map[string]*string                 `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                             `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListAlertMetricGroupsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListAlertMetricGroupsResponse) String() string {
	return dara.Prettify(s)
}

func (s ListAlertMetricGroupsResponse) GoString() string {
	return s.String()
}

func (s *ListAlertMetricGroupsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListAlertMetricGroupsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListAlertMetricGroupsResponse) GetBody() *ListAlertMetricGroupsResponseBody {
	return s.Body
}

func (s *ListAlertMetricGroupsResponse) SetHeaders(v map[string]*string) *ListAlertMetricGroupsResponse {
	s.Headers = v
	return s
}

func (s *ListAlertMetricGroupsResponse) SetStatusCode(v int32) *ListAlertMetricGroupsResponse {
	s.StatusCode = &v
	return s
}

func (s *ListAlertMetricGroupsResponse) SetBody(v *ListAlertMetricGroupsResponseBody) *ListAlertMetricGroupsResponse {
	s.Body = v
	return s
}

func (s *ListAlertMetricGroupsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
