// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteCrossRegionReplicationResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DeleteCrossRegionReplicationResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DeleteCrossRegionReplicationResponse
	GetStatusCode() *int32
	SetBody(v *DeleteCrossRegionReplicationResponseBody) *DeleteCrossRegionReplicationResponse
	GetBody() *DeleteCrossRegionReplicationResponseBody
}

type DeleteCrossRegionReplicationResponse struct {
	Headers    map[string]*string                        `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                    `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DeleteCrossRegionReplicationResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DeleteCrossRegionReplicationResponse) String() string {
	return dara.Prettify(s)
}

func (s DeleteCrossRegionReplicationResponse) GoString() string {
	return s.String()
}

func (s *DeleteCrossRegionReplicationResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DeleteCrossRegionReplicationResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DeleteCrossRegionReplicationResponse) GetBody() *DeleteCrossRegionReplicationResponseBody {
	return s.Body
}

func (s *DeleteCrossRegionReplicationResponse) SetHeaders(v map[string]*string) *DeleteCrossRegionReplicationResponse {
	s.Headers = v
	return s
}

func (s *DeleteCrossRegionReplicationResponse) SetStatusCode(v int32) *DeleteCrossRegionReplicationResponse {
	s.StatusCode = &v
	return s
}

func (s *DeleteCrossRegionReplicationResponse) SetBody(v *DeleteCrossRegionReplicationResponseBody) *DeleteCrossRegionReplicationResponse {
	s.Body = v
	return s
}

func (s *DeleteCrossRegionReplicationResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
