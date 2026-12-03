// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCancelSessionRunResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *CancelSessionRunResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *CancelSessionRunResponse
	GetStatusCode() *int32
	SetBody(v *CancelSessionRunResponseBody) *CancelSessionRunResponse
	GetBody() *CancelSessionRunResponseBody
}

type CancelSessionRunResponse struct {
	Headers    map[string]*string            `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                        `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CancelSessionRunResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CancelSessionRunResponse) String() string {
	return dara.Prettify(s)
}

func (s CancelSessionRunResponse) GoString() string {
	return s.String()
}

func (s *CancelSessionRunResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *CancelSessionRunResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *CancelSessionRunResponse) GetBody() *CancelSessionRunResponseBody {
	return s.Body
}

func (s *CancelSessionRunResponse) SetHeaders(v map[string]*string) *CancelSessionRunResponse {
	s.Headers = v
	return s
}

func (s *CancelSessionRunResponse) SetStatusCode(v int32) *CancelSessionRunResponse {
	s.StatusCode = &v
	return s
}

func (s *CancelSessionRunResponse) SetBody(v *CancelSessionRunResponseBody) *CancelSessionRunResponse {
	s.Body = v
	return s
}

func (s *CancelSessionRunResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
