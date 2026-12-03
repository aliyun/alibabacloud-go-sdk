// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iReversedEnableReplicationResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ReversedEnableReplicationResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ReversedEnableReplicationResponse
	GetStatusCode() *int32
	SetBody(v *ReversedEnableReplicationResponseBody) *ReversedEnableReplicationResponse
	GetBody() *ReversedEnableReplicationResponseBody
}

type ReversedEnableReplicationResponse struct {
	Headers    map[string]*string                     `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                 `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ReversedEnableReplicationResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ReversedEnableReplicationResponse) String() string {
	return dara.Prettify(s)
}

func (s ReversedEnableReplicationResponse) GoString() string {
	return s.String()
}

func (s *ReversedEnableReplicationResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ReversedEnableReplicationResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ReversedEnableReplicationResponse) GetBody() *ReversedEnableReplicationResponseBody {
	return s.Body
}

func (s *ReversedEnableReplicationResponse) SetHeaders(v map[string]*string) *ReversedEnableReplicationResponse {
	s.Headers = v
	return s
}

func (s *ReversedEnableReplicationResponse) SetStatusCode(v int32) *ReversedEnableReplicationResponse {
	s.StatusCode = &v
	return s
}

func (s *ReversedEnableReplicationResponse) SetBody(v *ReversedEnableReplicationResponseBody) *ReversedEnableReplicationResponse {
	s.Body = v
	return s
}

func (s *ReversedEnableReplicationResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
