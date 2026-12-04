// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSwitchCrossRegionReplicationResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *SwitchCrossRegionReplicationResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *SwitchCrossRegionReplicationResponse
	GetStatusCode() *int32
	SetBody(v *SwitchCrossRegionReplicationResponseBody) *SwitchCrossRegionReplicationResponse
	GetBody() *SwitchCrossRegionReplicationResponseBody
}

type SwitchCrossRegionReplicationResponse struct {
	Headers    map[string]*string                        `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                    `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *SwitchCrossRegionReplicationResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s SwitchCrossRegionReplicationResponse) String() string {
	return dara.Prettify(s)
}

func (s SwitchCrossRegionReplicationResponse) GoString() string {
	return s.String()
}

func (s *SwitchCrossRegionReplicationResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *SwitchCrossRegionReplicationResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *SwitchCrossRegionReplicationResponse) GetBody() *SwitchCrossRegionReplicationResponseBody {
	return s.Body
}

func (s *SwitchCrossRegionReplicationResponse) SetHeaders(v map[string]*string) *SwitchCrossRegionReplicationResponse {
	s.Headers = v
	return s
}

func (s *SwitchCrossRegionReplicationResponse) SetStatusCode(v int32) *SwitchCrossRegionReplicationResponse {
	s.StatusCode = &v
	return s
}

func (s *SwitchCrossRegionReplicationResponse) SetBody(v *SwitchCrossRegionReplicationResponseBody) *SwitchCrossRegionReplicationResponse {
	s.Body = v
	return s
}

func (s *SwitchCrossRegionReplicationResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
