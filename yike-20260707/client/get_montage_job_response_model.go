// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetMontageJobResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetMontageJobResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetMontageJobResponse
	GetStatusCode() *int32
	SetBody(v *GetMontageJobResponseBody) *GetMontageJobResponse
	GetBody() *GetMontageJobResponseBody
}

type GetMontageJobResponse struct {
	Headers    map[string]*string         `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                     `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetMontageJobResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetMontageJobResponse) String() string {
	return dara.Prettify(s)
}

func (s GetMontageJobResponse) GoString() string {
	return s.String()
}

func (s *GetMontageJobResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetMontageJobResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetMontageJobResponse) GetBody() *GetMontageJobResponseBody {
	return s.Body
}

func (s *GetMontageJobResponse) SetHeaders(v map[string]*string) *GetMontageJobResponse {
	s.Headers = v
	return s
}

func (s *GetMontageJobResponse) SetStatusCode(v int32) *GetMontageJobResponse {
	s.StatusCode = &v
	return s
}

func (s *GetMontageJobResponse) SetBody(v *GetMontageJobResponseBody) *GetMontageJobResponse {
	s.Body = v
	return s
}

func (s *GetMontageJobResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
