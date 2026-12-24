// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCountAlertHistoriesByTimeResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *CountAlertHistoriesByTimeResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *CountAlertHistoriesByTimeResponse
	GetStatusCode() *int32
	SetBody(v *CountAlertHistoriesByTimeResponseBody) *CountAlertHistoriesByTimeResponse
	GetBody() *CountAlertHistoriesByTimeResponseBody
}

type CountAlertHistoriesByTimeResponse struct {
	Headers    map[string]*string                     `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                 `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CountAlertHistoriesByTimeResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CountAlertHistoriesByTimeResponse) String() string {
	return dara.Prettify(s)
}

func (s CountAlertHistoriesByTimeResponse) GoString() string {
	return s.String()
}

func (s *CountAlertHistoriesByTimeResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *CountAlertHistoriesByTimeResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *CountAlertHistoriesByTimeResponse) GetBody() *CountAlertHistoriesByTimeResponseBody {
	return s.Body
}

func (s *CountAlertHistoriesByTimeResponse) SetHeaders(v map[string]*string) *CountAlertHistoriesByTimeResponse {
	s.Headers = v
	return s
}

func (s *CountAlertHistoriesByTimeResponse) SetStatusCode(v int32) *CountAlertHistoriesByTimeResponse {
	s.StatusCode = &v
	return s
}

func (s *CountAlertHistoriesByTimeResponse) SetBody(v *CountAlertHistoriesByTimeResponseBody) *CountAlertHistoriesByTimeResponse {
	s.Body = v
	return s
}

func (s *CountAlertHistoriesByTimeResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
