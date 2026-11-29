// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateMultiModalTaskResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *CreateMultiModalTaskResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *CreateMultiModalTaskResponse
	GetStatusCode() *int32
	SetBody(v *CreateMultiModalTaskResponseBody) *CreateMultiModalTaskResponse
	GetBody() *CreateMultiModalTaskResponseBody
}

type CreateMultiModalTaskResponse struct {
	Headers    map[string]*string                `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                            `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CreateMultiModalTaskResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CreateMultiModalTaskResponse) String() string {
	return dara.Prettify(s)
}

func (s CreateMultiModalTaskResponse) GoString() string {
	return s.String()
}

func (s *CreateMultiModalTaskResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *CreateMultiModalTaskResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *CreateMultiModalTaskResponse) GetBody() *CreateMultiModalTaskResponseBody {
	return s.Body
}

func (s *CreateMultiModalTaskResponse) SetHeaders(v map[string]*string) *CreateMultiModalTaskResponse {
	s.Headers = v
	return s
}

func (s *CreateMultiModalTaskResponse) SetStatusCode(v int32) *CreateMultiModalTaskResponse {
	s.StatusCode = &v
	return s
}

func (s *CreateMultiModalTaskResponse) SetBody(v *CreateMultiModalTaskResponseBody) *CreateMultiModalTaskResponse {
	s.Body = v
	return s
}

func (s *CreateMultiModalTaskResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
