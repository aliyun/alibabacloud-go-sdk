// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDisableSnapshotWarmupResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DisableSnapshotWarmupResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DisableSnapshotWarmupResponse
	GetStatusCode() *int32
	SetBody(v *DisableSnapshotWarmupResponseBody) *DisableSnapshotWarmupResponse
	GetBody() *DisableSnapshotWarmupResponseBody
}

type DisableSnapshotWarmupResponse struct {
	Headers    map[string]*string                 `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                             `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DisableSnapshotWarmupResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DisableSnapshotWarmupResponse) String() string {
	return dara.Prettify(s)
}

func (s DisableSnapshotWarmupResponse) GoString() string {
	return s.String()
}

func (s *DisableSnapshotWarmupResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DisableSnapshotWarmupResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DisableSnapshotWarmupResponse) GetBody() *DisableSnapshotWarmupResponseBody {
	return s.Body
}

func (s *DisableSnapshotWarmupResponse) SetHeaders(v map[string]*string) *DisableSnapshotWarmupResponse {
	s.Headers = v
	return s
}

func (s *DisableSnapshotWarmupResponse) SetStatusCode(v int32) *DisableSnapshotWarmupResponse {
	s.StatusCode = &v
	return s
}

func (s *DisableSnapshotWarmupResponse) SetBody(v *DisableSnapshotWarmupResponseBody) *DisableSnapshotWarmupResponse {
	s.Body = v
	return s
}

func (s *DisableSnapshotWarmupResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
