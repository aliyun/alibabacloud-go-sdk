// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListFeatureDesignCasesResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListFeatureDesignCasesResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListFeatureDesignCasesResponse
	GetStatusCode() *int32
	SetBody(v *ListFeatureDesignCasesResponseBody) *ListFeatureDesignCasesResponse
	GetBody() *ListFeatureDesignCasesResponseBody
}

type ListFeatureDesignCasesResponse struct {
	Headers    map[string]*string                  `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                              `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListFeatureDesignCasesResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListFeatureDesignCasesResponse) String() string {
	return dara.Prettify(s)
}

func (s ListFeatureDesignCasesResponse) GoString() string {
	return s.String()
}

func (s *ListFeatureDesignCasesResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListFeatureDesignCasesResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListFeatureDesignCasesResponse) GetBody() *ListFeatureDesignCasesResponseBody {
	return s.Body
}

func (s *ListFeatureDesignCasesResponse) SetHeaders(v map[string]*string) *ListFeatureDesignCasesResponse {
	s.Headers = v
	return s
}

func (s *ListFeatureDesignCasesResponse) SetStatusCode(v int32) *ListFeatureDesignCasesResponse {
	s.StatusCode = &v
	return s
}

func (s *ListFeatureDesignCasesResponse) SetBody(v *ListFeatureDesignCasesResponseBody) *ListFeatureDesignCasesResponse {
	s.Body = v
	return s
}

func (s *ListFeatureDesignCasesResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
