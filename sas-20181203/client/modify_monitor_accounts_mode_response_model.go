// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyMonitorAccountsModeResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ModifyMonitorAccountsModeResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ModifyMonitorAccountsModeResponse
	GetStatusCode() *int32
	SetBody(v *ModifyMonitorAccountsModeResponseBody) *ModifyMonitorAccountsModeResponse
	GetBody() *ModifyMonitorAccountsModeResponseBody
}

type ModifyMonitorAccountsModeResponse struct {
	Headers    map[string]*string                     `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                 `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ModifyMonitorAccountsModeResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ModifyMonitorAccountsModeResponse) String() string {
	return dara.Prettify(s)
}

func (s ModifyMonitorAccountsModeResponse) GoString() string {
	return s.String()
}

func (s *ModifyMonitorAccountsModeResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ModifyMonitorAccountsModeResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ModifyMonitorAccountsModeResponse) GetBody() *ModifyMonitorAccountsModeResponseBody {
	return s.Body
}

func (s *ModifyMonitorAccountsModeResponse) SetHeaders(v map[string]*string) *ModifyMonitorAccountsModeResponse {
	s.Headers = v
	return s
}

func (s *ModifyMonitorAccountsModeResponse) SetStatusCode(v int32) *ModifyMonitorAccountsModeResponse {
	s.StatusCode = &v
	return s
}

func (s *ModifyMonitorAccountsModeResponse) SetBody(v *ModifyMonitorAccountsModeResponseBody) *ModifyMonitorAccountsModeResponse {
	s.Body = v
	return s
}

func (s *ModifyMonitorAccountsModeResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
