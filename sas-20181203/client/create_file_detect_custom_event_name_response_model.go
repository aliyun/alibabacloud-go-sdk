// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateFileDetectCustomEventNameResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *CreateFileDetectCustomEventNameResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *CreateFileDetectCustomEventNameResponse
	GetStatusCode() *int32
	SetBody(v *CreateFileDetectCustomEventNameResponseBody) *CreateFileDetectCustomEventNameResponse
	GetBody() *CreateFileDetectCustomEventNameResponseBody
}

type CreateFileDetectCustomEventNameResponse struct {
	Headers    map[string]*string                           `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                       `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CreateFileDetectCustomEventNameResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CreateFileDetectCustomEventNameResponse) String() string {
	return dara.Prettify(s)
}

func (s CreateFileDetectCustomEventNameResponse) GoString() string {
	return s.String()
}

func (s *CreateFileDetectCustomEventNameResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *CreateFileDetectCustomEventNameResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *CreateFileDetectCustomEventNameResponse) GetBody() *CreateFileDetectCustomEventNameResponseBody {
	return s.Body
}

func (s *CreateFileDetectCustomEventNameResponse) SetHeaders(v map[string]*string) *CreateFileDetectCustomEventNameResponse {
	s.Headers = v
	return s
}

func (s *CreateFileDetectCustomEventNameResponse) SetStatusCode(v int32) *CreateFileDetectCustomEventNameResponse {
	s.StatusCode = &v
	return s
}

func (s *CreateFileDetectCustomEventNameResponse) SetBody(v *CreateFileDetectCustomEventNameResponseBody) *CreateFileDetectCustomEventNameResponse {
	s.Body = v
	return s
}

func (s *CreateFileDetectCustomEventNameResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
