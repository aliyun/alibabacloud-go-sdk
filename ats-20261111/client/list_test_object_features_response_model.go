// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListTestObjectFeaturesResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListTestObjectFeaturesResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListTestObjectFeaturesResponse
	GetStatusCode() *int32
	SetBody(v *ListTestObjectFeaturesResponseBody) *ListTestObjectFeaturesResponse
	GetBody() *ListTestObjectFeaturesResponseBody
}

type ListTestObjectFeaturesResponse struct {
	Headers    map[string]*string                  `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                              `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListTestObjectFeaturesResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListTestObjectFeaturesResponse) String() string {
	return dara.Prettify(s)
}

func (s ListTestObjectFeaturesResponse) GoString() string {
	return s.String()
}

func (s *ListTestObjectFeaturesResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListTestObjectFeaturesResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListTestObjectFeaturesResponse) GetBody() *ListTestObjectFeaturesResponseBody {
	return s.Body
}

func (s *ListTestObjectFeaturesResponse) SetHeaders(v map[string]*string) *ListTestObjectFeaturesResponse {
	s.Headers = v
	return s
}

func (s *ListTestObjectFeaturesResponse) SetStatusCode(v int32) *ListTestObjectFeaturesResponse {
	s.StatusCode = &v
	return s
}

func (s *ListTestObjectFeaturesResponse) SetBody(v *ListTestObjectFeaturesResponseBody) *ListTestObjectFeaturesResponse {
	s.Body = v
	return s
}

func (s *ListTestObjectFeaturesResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
