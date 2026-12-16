// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSubmitVideoEnhanceJobResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *SubmitVideoEnhanceJobResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *SubmitVideoEnhanceJobResponse
	GetStatusCode() *int32
	SetBody(v *SubmitVideoEnhanceJobResponseBody) *SubmitVideoEnhanceJobResponse
	GetBody() *SubmitVideoEnhanceJobResponseBody
}

type SubmitVideoEnhanceJobResponse struct {
	Headers    map[string]*string                 `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                             `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *SubmitVideoEnhanceJobResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s SubmitVideoEnhanceJobResponse) String() string {
	return dara.Prettify(s)
}

func (s SubmitVideoEnhanceJobResponse) GoString() string {
	return s.String()
}

func (s *SubmitVideoEnhanceJobResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *SubmitVideoEnhanceJobResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *SubmitVideoEnhanceJobResponse) GetBody() *SubmitVideoEnhanceJobResponseBody {
	return s.Body
}

func (s *SubmitVideoEnhanceJobResponse) SetHeaders(v map[string]*string) *SubmitVideoEnhanceJobResponse {
	s.Headers = v
	return s
}

func (s *SubmitVideoEnhanceJobResponse) SetStatusCode(v int32) *SubmitVideoEnhanceJobResponse {
	s.StatusCode = &v
	return s
}

func (s *SubmitVideoEnhanceJobResponse) SetBody(v *SubmitVideoEnhanceJobResponseBody) *SubmitVideoEnhanceJobResponse {
	s.Body = v
	return s
}

func (s *SubmitVideoEnhanceJobResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
