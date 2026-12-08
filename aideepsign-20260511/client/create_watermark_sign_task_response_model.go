// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateWatermarkSignTaskResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *CreateWatermarkSignTaskResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *CreateWatermarkSignTaskResponse
	GetStatusCode() *int32
	SetBody(v *CreateWatermarkSignTaskResponseBody) *CreateWatermarkSignTaskResponse
	GetBody() *CreateWatermarkSignTaskResponseBody
}

type CreateWatermarkSignTaskResponse struct {
	Headers    map[string]*string                   `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                               `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CreateWatermarkSignTaskResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CreateWatermarkSignTaskResponse) String() string {
	return dara.Prettify(s)
}

func (s CreateWatermarkSignTaskResponse) GoString() string {
	return s.String()
}

func (s *CreateWatermarkSignTaskResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *CreateWatermarkSignTaskResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *CreateWatermarkSignTaskResponse) GetBody() *CreateWatermarkSignTaskResponseBody {
	return s.Body
}

func (s *CreateWatermarkSignTaskResponse) SetHeaders(v map[string]*string) *CreateWatermarkSignTaskResponse {
	s.Headers = v
	return s
}

func (s *CreateWatermarkSignTaskResponse) SetStatusCode(v int32) *CreateWatermarkSignTaskResponse {
	s.StatusCode = &v
	return s
}

func (s *CreateWatermarkSignTaskResponse) SetBody(v *CreateWatermarkSignTaskResponseBody) *CreateWatermarkSignTaskResponse {
	s.Body = v
	return s
}

func (s *CreateWatermarkSignTaskResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
