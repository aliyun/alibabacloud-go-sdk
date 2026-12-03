// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeSitePairSecurityGroupMappingsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DescribeSitePairSecurityGroupMappingsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DescribeSitePairSecurityGroupMappingsResponse
	GetStatusCode() *int32
	SetBody(v *DescribeSitePairSecurityGroupMappingsResponseBody) *DescribeSitePairSecurityGroupMappingsResponse
	GetBody() *DescribeSitePairSecurityGroupMappingsResponseBody
}

type DescribeSitePairSecurityGroupMappingsResponse struct {
	Headers    map[string]*string                                 `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                             `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DescribeSitePairSecurityGroupMappingsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DescribeSitePairSecurityGroupMappingsResponse) String() string {
	return dara.Prettify(s)
}

func (s DescribeSitePairSecurityGroupMappingsResponse) GoString() string {
	return s.String()
}

func (s *DescribeSitePairSecurityGroupMappingsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DescribeSitePairSecurityGroupMappingsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DescribeSitePairSecurityGroupMappingsResponse) GetBody() *DescribeSitePairSecurityGroupMappingsResponseBody {
	return s.Body
}

func (s *DescribeSitePairSecurityGroupMappingsResponse) SetHeaders(v map[string]*string) *DescribeSitePairSecurityGroupMappingsResponse {
	s.Headers = v
	return s
}

func (s *DescribeSitePairSecurityGroupMappingsResponse) SetStatusCode(v int32) *DescribeSitePairSecurityGroupMappingsResponse {
	s.StatusCode = &v
	return s
}

func (s *DescribeSitePairSecurityGroupMappingsResponse) SetBody(v *DescribeSitePairSecurityGroupMappingsResponseBody) *DescribeSitePairSecurityGroupMappingsResponse {
	s.Body = v
	return s
}

func (s *DescribeSitePairSecurityGroupMappingsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
