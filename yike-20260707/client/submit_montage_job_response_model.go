// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSubmitMontageJobResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *SubmitMontageJobResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *SubmitMontageJobResponse
	GetStatusCode() *int32
	SetBody(v *SubmitMontageJobResponseBody) *SubmitMontageJobResponse
	GetBody() *SubmitMontageJobResponseBody
}

type SubmitMontageJobResponse struct {
	Headers    map[string]*string            `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                        `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *SubmitMontageJobResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s SubmitMontageJobResponse) String() string {
	return dara.Prettify(s)
}

func (s SubmitMontageJobResponse) GoString() string {
	return s.String()
}

func (s *SubmitMontageJobResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *SubmitMontageJobResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *SubmitMontageJobResponse) GetBody() *SubmitMontageJobResponseBody {
	return s.Body
}

func (s *SubmitMontageJobResponse) SetHeaders(v map[string]*string) *SubmitMontageJobResponse {
	s.Headers = v
	return s
}

func (s *SubmitMontageJobResponse) SetStatusCode(v int32) *SubmitMontageJobResponse {
	s.StatusCode = &v
	return s
}

func (s *SubmitMontageJobResponse) SetBody(v *SubmitMontageJobResponseBody) *SubmitMontageJobResponse {
	s.Body = v
	return s
}

func (s *SubmitMontageJobResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
