// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSwitchBatchTaskTypeResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *SwitchBatchTaskTypeResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *SwitchBatchTaskTypeResponse
	GetStatusCode() *int32
	SetBody(v *SwitchBatchTaskTypeResponseBody) *SwitchBatchTaskTypeResponse
	GetBody() *SwitchBatchTaskTypeResponseBody
}

type SwitchBatchTaskTypeResponse struct {
	Headers    map[string]*string               `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                           `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *SwitchBatchTaskTypeResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s SwitchBatchTaskTypeResponse) String() string {
	return dara.Prettify(s)
}

func (s SwitchBatchTaskTypeResponse) GoString() string {
	return s.String()
}

func (s *SwitchBatchTaskTypeResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *SwitchBatchTaskTypeResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *SwitchBatchTaskTypeResponse) GetBody() *SwitchBatchTaskTypeResponseBody {
	return s.Body
}

func (s *SwitchBatchTaskTypeResponse) SetHeaders(v map[string]*string) *SwitchBatchTaskTypeResponse {
	s.Headers = v
	return s
}

func (s *SwitchBatchTaskTypeResponse) SetStatusCode(v int32) *SwitchBatchTaskTypeResponse {
	s.StatusCode = &v
	return s
}

func (s *SwitchBatchTaskTypeResponse) SetBody(v *SwitchBatchTaskTypeResponseBody) *SwitchBatchTaskTypeResponse {
	s.Body = v
	return s
}

func (s *SwitchBatchTaskTypeResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
