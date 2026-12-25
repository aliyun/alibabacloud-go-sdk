// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iTriggerGatewayRemoteSyncResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *TriggerGatewayRemoteSyncResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *TriggerGatewayRemoteSyncResponse
	GetStatusCode() *int32
	SetBody(v *TriggerGatewayRemoteSyncResponseBody) *TriggerGatewayRemoteSyncResponse
	GetBody() *TriggerGatewayRemoteSyncResponseBody
}

type TriggerGatewayRemoteSyncResponse struct {
	Headers    map[string]*string                    `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *TriggerGatewayRemoteSyncResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s TriggerGatewayRemoteSyncResponse) String() string {
	return dara.Prettify(s)
}

func (s TriggerGatewayRemoteSyncResponse) GoString() string {
	return s.String()
}

func (s *TriggerGatewayRemoteSyncResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *TriggerGatewayRemoteSyncResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *TriggerGatewayRemoteSyncResponse) GetBody() *TriggerGatewayRemoteSyncResponseBody {
	return s.Body
}

func (s *TriggerGatewayRemoteSyncResponse) SetHeaders(v map[string]*string) *TriggerGatewayRemoteSyncResponse {
	s.Headers = v
	return s
}

func (s *TriggerGatewayRemoteSyncResponse) SetStatusCode(v int32) *TriggerGatewayRemoteSyncResponse {
	s.StatusCode = &v
	return s
}

func (s *TriggerGatewayRemoteSyncResponse) SetBody(v *TriggerGatewayRemoteSyncResponseBody) *TriggerGatewayRemoteSyncResponse {
	s.Body = v
	return s
}

func (s *TriggerGatewayRemoteSyncResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
