// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetMmsNetworkBandwidthResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetMmsNetworkBandwidthResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetMmsNetworkBandwidthResponse
	GetStatusCode() *int32
	SetBody(v *GetMmsNetworkBandwidthResponseBody) *GetMmsNetworkBandwidthResponse
	GetBody() *GetMmsNetworkBandwidthResponseBody
}

type GetMmsNetworkBandwidthResponse struct {
	Headers    map[string]*string                  `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                              `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetMmsNetworkBandwidthResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetMmsNetworkBandwidthResponse) String() string {
	return dara.Prettify(s)
}

func (s GetMmsNetworkBandwidthResponse) GoString() string {
	return s.String()
}

func (s *GetMmsNetworkBandwidthResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetMmsNetworkBandwidthResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetMmsNetworkBandwidthResponse) GetBody() *GetMmsNetworkBandwidthResponseBody {
	return s.Body
}

func (s *GetMmsNetworkBandwidthResponse) SetHeaders(v map[string]*string) *GetMmsNetworkBandwidthResponse {
	s.Headers = v
	return s
}

func (s *GetMmsNetworkBandwidthResponse) SetStatusCode(v int32) *GetMmsNetworkBandwidthResponse {
	s.StatusCode = &v
	return s
}

func (s *GetMmsNetworkBandwidthResponse) SetBody(v *GetMmsNetworkBandwidthResponseBody) *GetMmsNetworkBandwidthResponse {
	s.Body = v
	return s
}

func (s *GetMmsNetworkBandwidthResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
