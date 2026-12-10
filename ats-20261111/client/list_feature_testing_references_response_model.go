// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListFeatureTestingReferencesResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListFeatureTestingReferencesResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListFeatureTestingReferencesResponse
	GetStatusCode() *int32
	SetBody(v *ListFeatureTestingReferencesResponseBody) *ListFeatureTestingReferencesResponse
	GetBody() *ListFeatureTestingReferencesResponseBody
}

type ListFeatureTestingReferencesResponse struct {
	Headers    map[string]*string                        `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                    `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListFeatureTestingReferencesResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListFeatureTestingReferencesResponse) String() string {
	return dara.Prettify(s)
}

func (s ListFeatureTestingReferencesResponse) GoString() string {
	return s.String()
}

func (s *ListFeatureTestingReferencesResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListFeatureTestingReferencesResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListFeatureTestingReferencesResponse) GetBody() *ListFeatureTestingReferencesResponseBody {
	return s.Body
}

func (s *ListFeatureTestingReferencesResponse) SetHeaders(v map[string]*string) *ListFeatureTestingReferencesResponse {
	s.Headers = v
	return s
}

func (s *ListFeatureTestingReferencesResponse) SetStatusCode(v int32) *ListFeatureTestingReferencesResponse {
	s.StatusCode = &v
	return s
}

func (s *ListFeatureTestingReferencesResponse) SetBody(v *ListFeatureTestingReferencesResponseBody) *ListFeatureTestingReferencesResponse {
	s.Body = v
	return s
}

func (s *ListFeatureTestingReferencesResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
