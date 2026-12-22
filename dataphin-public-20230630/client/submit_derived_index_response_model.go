// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSubmitDerivedIndexResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *SubmitDerivedIndexResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *SubmitDerivedIndexResponse
	GetStatusCode() *int32
	SetBody(v *SubmitDerivedIndexResponseBody) *SubmitDerivedIndexResponse
	GetBody() *SubmitDerivedIndexResponseBody
}

type SubmitDerivedIndexResponse struct {
	Headers    map[string]*string              `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                          `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *SubmitDerivedIndexResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s SubmitDerivedIndexResponse) String() string {
	return dara.Prettify(s)
}

func (s SubmitDerivedIndexResponse) GoString() string {
	return s.String()
}

func (s *SubmitDerivedIndexResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *SubmitDerivedIndexResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *SubmitDerivedIndexResponse) GetBody() *SubmitDerivedIndexResponseBody {
	return s.Body
}

func (s *SubmitDerivedIndexResponse) SetHeaders(v map[string]*string) *SubmitDerivedIndexResponse {
	s.Headers = v
	return s
}

func (s *SubmitDerivedIndexResponse) SetStatusCode(v int32) *SubmitDerivedIndexResponse {
	s.StatusCode = &v
	return s
}

func (s *SubmitDerivedIndexResponse) SetBody(v *SubmitDerivedIndexResponseBody) *SubmitDerivedIndexResponse {
	s.Body = v
	return s
}

func (s *SubmitDerivedIndexResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
