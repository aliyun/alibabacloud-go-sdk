// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDisableReplicationResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DisableReplicationResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DisableReplicationResponse
	GetStatusCode() *int32
	SetBody(v *DisableReplicationResponseBody) *DisableReplicationResponse
	GetBody() *DisableReplicationResponseBody
}

type DisableReplicationResponse struct {
	Headers    map[string]*string              `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                          `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DisableReplicationResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DisableReplicationResponse) String() string {
	return dara.Prettify(s)
}

func (s DisableReplicationResponse) GoString() string {
	return s.String()
}

func (s *DisableReplicationResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DisableReplicationResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DisableReplicationResponse) GetBody() *DisableReplicationResponseBody {
	return s.Body
}

func (s *DisableReplicationResponse) SetHeaders(v map[string]*string) *DisableReplicationResponse {
	s.Headers = v
	return s
}

func (s *DisableReplicationResponse) SetStatusCode(v int32) *DisableReplicationResponse {
	s.StatusCode = &v
	return s
}

func (s *DisableReplicationResponse) SetBody(v *DisableReplicationResponseBody) *DisableReplicationResponse {
	s.Body = v
	return s
}

func (s *DisableReplicationResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
