// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeLangfuseSSOSettingsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DescribeLangfuseSSOSettingsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DescribeLangfuseSSOSettingsResponse
	GetStatusCode() *int32
	SetBody(v *DescribeLangfuseSSOSettingsResponseBody) *DescribeLangfuseSSOSettingsResponse
	GetBody() *DescribeLangfuseSSOSettingsResponseBody
}

type DescribeLangfuseSSOSettingsResponse struct {
	Headers    map[string]*string                       `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                   `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DescribeLangfuseSSOSettingsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DescribeLangfuseSSOSettingsResponse) String() string {
	return dara.Prettify(s)
}

func (s DescribeLangfuseSSOSettingsResponse) GoString() string {
	return s.String()
}

func (s *DescribeLangfuseSSOSettingsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DescribeLangfuseSSOSettingsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DescribeLangfuseSSOSettingsResponse) GetBody() *DescribeLangfuseSSOSettingsResponseBody {
	return s.Body
}

func (s *DescribeLangfuseSSOSettingsResponse) SetHeaders(v map[string]*string) *DescribeLangfuseSSOSettingsResponse {
	s.Headers = v
	return s
}

func (s *DescribeLangfuseSSOSettingsResponse) SetStatusCode(v int32) *DescribeLangfuseSSOSettingsResponse {
	s.StatusCode = &v
	return s
}

func (s *DescribeLangfuseSSOSettingsResponse) SetBody(v *DescribeLangfuseSSOSettingsResponseBody) *DescribeLangfuseSSOSettingsResponse {
	s.Body = v
	return s
}

func (s *DescribeLangfuseSSOSettingsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
