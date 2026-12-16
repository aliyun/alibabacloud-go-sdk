// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListFileDetectCustomEventNameResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListFileDetectCustomEventNameResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListFileDetectCustomEventNameResponse
	GetStatusCode() *int32
	SetBody(v *ListFileDetectCustomEventNameResponseBody) *ListFileDetectCustomEventNameResponse
	GetBody() *ListFileDetectCustomEventNameResponseBody
}

type ListFileDetectCustomEventNameResponse struct {
	Headers    map[string]*string                         `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                     `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListFileDetectCustomEventNameResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListFileDetectCustomEventNameResponse) String() string {
	return dara.Prettify(s)
}

func (s ListFileDetectCustomEventNameResponse) GoString() string {
	return s.String()
}

func (s *ListFileDetectCustomEventNameResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListFileDetectCustomEventNameResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListFileDetectCustomEventNameResponse) GetBody() *ListFileDetectCustomEventNameResponseBody {
	return s.Body
}

func (s *ListFileDetectCustomEventNameResponse) SetHeaders(v map[string]*string) *ListFileDetectCustomEventNameResponse {
	s.Headers = v
	return s
}

func (s *ListFileDetectCustomEventNameResponse) SetStatusCode(v int32) *ListFileDetectCustomEventNameResponse {
	s.StatusCode = &v
	return s
}

func (s *ListFileDetectCustomEventNameResponse) SetBody(v *ListFileDetectCustomEventNameResponseBody) *ListFileDetectCustomEventNameResponse {
	s.Body = v
	return s
}

func (s *ListFileDetectCustomEventNameResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
