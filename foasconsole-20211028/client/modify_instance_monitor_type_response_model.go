// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyInstanceMonitorTypeResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ModifyInstanceMonitorTypeResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ModifyInstanceMonitorTypeResponse
	GetStatusCode() *int32
	SetBody(v *ModifyInstanceMonitorTypeResponseBody) *ModifyInstanceMonitorTypeResponse
	GetBody() *ModifyInstanceMonitorTypeResponseBody
}

type ModifyInstanceMonitorTypeResponse struct {
	Headers    map[string]*string                     `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                 `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ModifyInstanceMonitorTypeResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ModifyInstanceMonitorTypeResponse) String() string {
	return dara.Prettify(s)
}

func (s ModifyInstanceMonitorTypeResponse) GoString() string {
	return s.String()
}

func (s *ModifyInstanceMonitorTypeResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ModifyInstanceMonitorTypeResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ModifyInstanceMonitorTypeResponse) GetBody() *ModifyInstanceMonitorTypeResponseBody {
	return s.Body
}

func (s *ModifyInstanceMonitorTypeResponse) SetHeaders(v map[string]*string) *ModifyInstanceMonitorTypeResponse {
	s.Headers = v
	return s
}

func (s *ModifyInstanceMonitorTypeResponse) SetStatusCode(v int32) *ModifyInstanceMonitorTypeResponse {
	s.StatusCode = &v
	return s
}

func (s *ModifyInstanceMonitorTypeResponse) SetBody(v *ModifyInstanceMonitorTypeResponseBody) *ModifyInstanceMonitorTypeResponse {
	s.Body = v
	return s
}

func (s *ModifyInstanceMonitorTypeResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
