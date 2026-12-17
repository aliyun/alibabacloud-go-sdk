// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCountAlertHistoriesByFieldsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *CountAlertHistoriesByFieldsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *CountAlertHistoriesByFieldsResponse
	GetStatusCode() *int32
	SetBody(v *CountAlertHistoriesByFieldsResponseBody) *CountAlertHistoriesByFieldsResponse
	GetBody() *CountAlertHistoriesByFieldsResponseBody
}

type CountAlertHistoriesByFieldsResponse struct {
	Headers    map[string]*string                       `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                   `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CountAlertHistoriesByFieldsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CountAlertHistoriesByFieldsResponse) String() string {
	return dara.Prettify(s)
}

func (s CountAlertHistoriesByFieldsResponse) GoString() string {
	return s.String()
}

func (s *CountAlertHistoriesByFieldsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *CountAlertHistoriesByFieldsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *CountAlertHistoriesByFieldsResponse) GetBody() *CountAlertHistoriesByFieldsResponseBody {
	return s.Body
}

func (s *CountAlertHistoriesByFieldsResponse) SetHeaders(v map[string]*string) *CountAlertHistoriesByFieldsResponse {
	s.Headers = v
	return s
}

func (s *CountAlertHistoriesByFieldsResponse) SetStatusCode(v int32) *CountAlertHistoriesByFieldsResponse {
	s.StatusCode = &v
	return s
}

func (s *CountAlertHistoriesByFieldsResponse) SetBody(v *CountAlertHistoriesByFieldsResponseBody) *CountAlertHistoriesByFieldsResponse {
	s.Body = v
	return s
}

func (s *CountAlertHistoriesByFieldsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
