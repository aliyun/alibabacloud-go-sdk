// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetEcsQuotaUsageResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetEcsQuotaUsageResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetEcsQuotaUsageResponse
	GetStatusCode() *int32
	SetBody(v *GetEcsQuotaUsageResponseBody) *GetEcsQuotaUsageResponse
	GetBody() *GetEcsQuotaUsageResponseBody
}

type GetEcsQuotaUsageResponse struct {
	Headers    map[string]*string            `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                        `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetEcsQuotaUsageResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetEcsQuotaUsageResponse) String() string {
	return dara.Prettify(s)
}

func (s GetEcsQuotaUsageResponse) GoString() string {
	return s.String()
}

func (s *GetEcsQuotaUsageResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetEcsQuotaUsageResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetEcsQuotaUsageResponse) GetBody() *GetEcsQuotaUsageResponseBody {
	return s.Body
}

func (s *GetEcsQuotaUsageResponse) SetHeaders(v map[string]*string) *GetEcsQuotaUsageResponse {
	s.Headers = v
	return s
}

func (s *GetEcsQuotaUsageResponse) SetStatusCode(v int32) *GetEcsQuotaUsageResponse {
	s.StatusCode = &v
	return s
}

func (s *GetEcsQuotaUsageResponse) SetBody(v *GetEcsQuotaUsageResponseBody) *GetEcsQuotaUsageResponse {
	s.Body = v
	return s
}

func (s *GetEcsQuotaUsageResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
