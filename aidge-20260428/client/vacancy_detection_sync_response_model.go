// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iVacancyDetectionSyncResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *VacancyDetectionSyncResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *VacancyDetectionSyncResponse
	GetStatusCode() *int32
	SetBody(v *VacancyDetectionSyncResponseBody) *VacancyDetectionSyncResponse
	GetBody() *VacancyDetectionSyncResponseBody
}

type VacancyDetectionSyncResponse struct {
	Headers    map[string]*string                `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                            `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *VacancyDetectionSyncResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s VacancyDetectionSyncResponse) String() string {
	return dara.Prettify(s)
}

func (s VacancyDetectionSyncResponse) GoString() string {
	return s.String()
}

func (s *VacancyDetectionSyncResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *VacancyDetectionSyncResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *VacancyDetectionSyncResponse) GetBody() *VacancyDetectionSyncResponseBody {
	return s.Body
}

func (s *VacancyDetectionSyncResponse) SetHeaders(v map[string]*string) *VacancyDetectionSyncResponse {
	s.Headers = v
	return s
}

func (s *VacancyDetectionSyncResponse) SetStatusCode(v int32) *VacancyDetectionSyncResponse {
	s.StatusCode = &v
	return s
}

func (s *VacancyDetectionSyncResponse) SetBody(v *VacancyDetectionSyncResponseBody) *VacancyDetectionSyncResponse {
	s.Body = v
	return s
}

func (s *VacancyDetectionSyncResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
