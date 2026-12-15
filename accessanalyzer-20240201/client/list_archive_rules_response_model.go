// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListArchiveRulesResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListArchiveRulesResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListArchiveRulesResponse
	GetStatusCode() *int32
	SetBody(v *ListArchiveRulesResponseBody) *ListArchiveRulesResponse
	GetBody() *ListArchiveRulesResponseBody
}

type ListArchiveRulesResponse struct {
	Headers    map[string]*string            `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                        `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListArchiveRulesResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListArchiveRulesResponse) String() string {
	return dara.Prettify(s)
}

func (s ListArchiveRulesResponse) GoString() string {
	return s.String()
}

func (s *ListArchiveRulesResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListArchiveRulesResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListArchiveRulesResponse) GetBody() *ListArchiveRulesResponseBody {
	return s.Body
}

func (s *ListArchiveRulesResponse) SetHeaders(v map[string]*string) *ListArchiveRulesResponse {
	s.Headers = v
	return s
}

func (s *ListArchiveRulesResponse) SetStatusCode(v int32) *ListArchiveRulesResponse {
	s.StatusCode = &v
	return s
}

func (s *ListArchiveRulesResponse) SetBody(v *ListArchiveRulesResponseBody) *ListArchiveRulesResponse {
	s.Body = v
	return s
}

func (s *ListArchiveRulesResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
