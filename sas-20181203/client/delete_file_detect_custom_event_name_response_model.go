// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteFileDetectCustomEventNameResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DeleteFileDetectCustomEventNameResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DeleteFileDetectCustomEventNameResponse
	GetStatusCode() *int32
	SetBody(v *DeleteFileDetectCustomEventNameResponseBody) *DeleteFileDetectCustomEventNameResponse
	GetBody() *DeleteFileDetectCustomEventNameResponseBody
}

type DeleteFileDetectCustomEventNameResponse struct {
	Headers    map[string]*string                           `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                       `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DeleteFileDetectCustomEventNameResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DeleteFileDetectCustomEventNameResponse) String() string {
	return dara.Prettify(s)
}

func (s DeleteFileDetectCustomEventNameResponse) GoString() string {
	return s.String()
}

func (s *DeleteFileDetectCustomEventNameResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DeleteFileDetectCustomEventNameResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DeleteFileDetectCustomEventNameResponse) GetBody() *DeleteFileDetectCustomEventNameResponseBody {
	return s.Body
}

func (s *DeleteFileDetectCustomEventNameResponse) SetHeaders(v map[string]*string) *DeleteFileDetectCustomEventNameResponse {
	s.Headers = v
	return s
}

func (s *DeleteFileDetectCustomEventNameResponse) SetStatusCode(v int32) *DeleteFileDetectCustomEventNameResponse {
	s.StatusCode = &v
	return s
}

func (s *DeleteFileDetectCustomEventNameResponse) SetBody(v *DeleteFileDetectCustomEventNameResponseBody) *DeleteFileDetectCustomEventNameResponse {
	s.Body = v
	return s
}

func (s *DeleteFileDetectCustomEventNameResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
