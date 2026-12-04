// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateCrossRegionReplicationResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *CreateCrossRegionReplicationResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *CreateCrossRegionReplicationResponse
	GetStatusCode() *int32
	SetBody(v *CreateCrossRegionReplicationResponseBody) *CreateCrossRegionReplicationResponse
	GetBody() *CreateCrossRegionReplicationResponseBody
}

type CreateCrossRegionReplicationResponse struct {
	Headers    map[string]*string                        `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                    `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CreateCrossRegionReplicationResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CreateCrossRegionReplicationResponse) String() string {
	return dara.Prettify(s)
}

func (s CreateCrossRegionReplicationResponse) GoString() string {
	return s.String()
}

func (s *CreateCrossRegionReplicationResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *CreateCrossRegionReplicationResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *CreateCrossRegionReplicationResponse) GetBody() *CreateCrossRegionReplicationResponseBody {
	return s.Body
}

func (s *CreateCrossRegionReplicationResponse) SetHeaders(v map[string]*string) *CreateCrossRegionReplicationResponse {
	s.Headers = v
	return s
}

func (s *CreateCrossRegionReplicationResponse) SetStatusCode(v int32) *CreateCrossRegionReplicationResponse {
	s.StatusCode = &v
	return s
}

func (s *CreateCrossRegionReplicationResponse) SetBody(v *CreateCrossRegionReplicationResponseBody) *CreateCrossRegionReplicationResponse {
	s.Body = v
	return s
}

func (s *CreateCrossRegionReplicationResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
