// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRemoveCommonBandwidthPackageIpsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *RemoveCommonBandwidthPackageIpsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *RemoveCommonBandwidthPackageIpsResponse
	GetStatusCode() *int32
	SetBody(v *RemoveCommonBandwidthPackageIpsResponseBody) *RemoveCommonBandwidthPackageIpsResponse
	GetBody() *RemoveCommonBandwidthPackageIpsResponseBody
}

type RemoveCommonBandwidthPackageIpsResponse struct {
	Headers    map[string]*string                           `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                       `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *RemoveCommonBandwidthPackageIpsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s RemoveCommonBandwidthPackageIpsResponse) String() string {
	return dara.Prettify(s)
}

func (s RemoveCommonBandwidthPackageIpsResponse) GoString() string {
	return s.String()
}

func (s *RemoveCommonBandwidthPackageIpsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *RemoveCommonBandwidthPackageIpsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *RemoveCommonBandwidthPackageIpsResponse) GetBody() *RemoveCommonBandwidthPackageIpsResponseBody {
	return s.Body
}

func (s *RemoveCommonBandwidthPackageIpsResponse) SetHeaders(v map[string]*string) *RemoveCommonBandwidthPackageIpsResponse {
	s.Headers = v
	return s
}

func (s *RemoveCommonBandwidthPackageIpsResponse) SetStatusCode(v int32) *RemoveCommonBandwidthPackageIpsResponse {
	s.StatusCode = &v
	return s
}

func (s *RemoveCommonBandwidthPackageIpsResponse) SetBody(v *RemoveCommonBandwidthPackageIpsResponseBody) *RemoveCommonBandwidthPackageIpsResponse {
	s.Body = v
	return s
}

func (s *RemoveCommonBandwidthPackageIpsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
