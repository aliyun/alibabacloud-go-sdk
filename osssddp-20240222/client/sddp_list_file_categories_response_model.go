// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSddpListFileCategoriesResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *SddpListFileCategoriesResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *SddpListFileCategoriesResponse
	GetStatusCode() *int32
	SetBody(v *SddpListFileCategoriesResponseBody) *SddpListFileCategoriesResponse
	GetBody() *SddpListFileCategoriesResponseBody
}

type SddpListFileCategoriesResponse struct {
	Headers    map[string]*string                  `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                              `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *SddpListFileCategoriesResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s SddpListFileCategoriesResponse) String() string {
	return dara.Prettify(s)
}

func (s SddpListFileCategoriesResponse) GoString() string {
	return s.String()
}

func (s *SddpListFileCategoriesResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *SddpListFileCategoriesResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *SddpListFileCategoriesResponse) GetBody() *SddpListFileCategoriesResponseBody {
	return s.Body
}

func (s *SddpListFileCategoriesResponse) SetHeaders(v map[string]*string) *SddpListFileCategoriesResponse {
	s.Headers = v
	return s
}

func (s *SddpListFileCategoriesResponse) SetStatusCode(v int32) *SddpListFileCategoriesResponse {
	s.StatusCode = &v
	return s
}

func (s *SddpListFileCategoriesResponse) SetBody(v *SddpListFileCategoriesResponseBody) *SddpListFileCategoriesResponse {
	s.Body = v
	return s
}

func (s *SddpListFileCategoriesResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
