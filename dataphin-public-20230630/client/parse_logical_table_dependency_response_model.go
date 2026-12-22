// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iParseLogicalTableDependencyResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ParseLogicalTableDependencyResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ParseLogicalTableDependencyResponse
	GetStatusCode() *int32
	SetBody(v *ParseLogicalTableDependencyResponseBody) *ParseLogicalTableDependencyResponse
	GetBody() *ParseLogicalTableDependencyResponseBody
}

type ParseLogicalTableDependencyResponse struct {
	Headers    map[string]*string                       `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                   `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ParseLogicalTableDependencyResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ParseLogicalTableDependencyResponse) String() string {
	return dara.Prettify(s)
}

func (s ParseLogicalTableDependencyResponse) GoString() string {
	return s.String()
}

func (s *ParseLogicalTableDependencyResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ParseLogicalTableDependencyResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ParseLogicalTableDependencyResponse) GetBody() *ParseLogicalTableDependencyResponseBody {
	return s.Body
}

func (s *ParseLogicalTableDependencyResponse) SetHeaders(v map[string]*string) *ParseLogicalTableDependencyResponse {
	s.Headers = v
	return s
}

func (s *ParseLogicalTableDependencyResponse) SetStatusCode(v int32) *ParseLogicalTableDependencyResponse {
	s.StatusCode = &v
	return s
}

func (s *ParseLogicalTableDependencyResponse) SetBody(v *ParseLogicalTableDependencyResponseBody) *ParseLogicalTableDependencyResponse {
	s.Body = v
	return s
}

func (s *ParseLogicalTableDependencyResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
