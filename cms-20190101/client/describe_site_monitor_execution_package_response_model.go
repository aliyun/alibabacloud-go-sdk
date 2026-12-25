// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeSiteMonitorExecutionPackageResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DescribeSiteMonitorExecutionPackageResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DescribeSiteMonitorExecutionPackageResponse
	GetStatusCode() *int32
	SetBody(v *DescribeSiteMonitorExecutionPackageResponseBody) *DescribeSiteMonitorExecutionPackageResponse
	GetBody() *DescribeSiteMonitorExecutionPackageResponseBody
}

type DescribeSiteMonitorExecutionPackageResponse struct {
	Headers    map[string]*string                               `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                           `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DescribeSiteMonitorExecutionPackageResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DescribeSiteMonitorExecutionPackageResponse) String() string {
	return dara.Prettify(s)
}

func (s DescribeSiteMonitorExecutionPackageResponse) GoString() string {
	return s.String()
}

func (s *DescribeSiteMonitorExecutionPackageResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DescribeSiteMonitorExecutionPackageResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DescribeSiteMonitorExecutionPackageResponse) GetBody() *DescribeSiteMonitorExecutionPackageResponseBody {
	return s.Body
}

func (s *DescribeSiteMonitorExecutionPackageResponse) SetHeaders(v map[string]*string) *DescribeSiteMonitorExecutionPackageResponse {
	s.Headers = v
	return s
}

func (s *DescribeSiteMonitorExecutionPackageResponse) SetStatusCode(v int32) *DescribeSiteMonitorExecutionPackageResponse {
	s.StatusCode = &v
	return s
}

func (s *DescribeSiteMonitorExecutionPackageResponse) SetBody(v *DescribeSiteMonitorExecutionPackageResponseBody) *DescribeSiteMonitorExecutionPackageResponse {
	s.Body = v
	return s
}

func (s *DescribeSiteMonitorExecutionPackageResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
