// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeSnapshotWarmupsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DescribeSnapshotWarmupsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DescribeSnapshotWarmupsResponse
	GetStatusCode() *int32
	SetBody(v *DescribeSnapshotWarmupsResponseBody) *DescribeSnapshotWarmupsResponse
	GetBody() *DescribeSnapshotWarmupsResponseBody
}

type DescribeSnapshotWarmupsResponse struct {
	Headers    map[string]*string                   `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                               `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DescribeSnapshotWarmupsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DescribeSnapshotWarmupsResponse) String() string {
	return dara.Prettify(s)
}

func (s DescribeSnapshotWarmupsResponse) GoString() string {
	return s.String()
}

func (s *DescribeSnapshotWarmupsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DescribeSnapshotWarmupsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DescribeSnapshotWarmupsResponse) GetBody() *DescribeSnapshotWarmupsResponseBody {
	return s.Body
}

func (s *DescribeSnapshotWarmupsResponse) SetHeaders(v map[string]*string) *DescribeSnapshotWarmupsResponse {
	s.Headers = v
	return s
}

func (s *DescribeSnapshotWarmupsResponse) SetStatusCode(v int32) *DescribeSnapshotWarmupsResponse {
	s.StatusCode = &v
	return s
}

func (s *DescribeSnapshotWarmupsResponse) SetBody(v *DescribeSnapshotWarmupsResponseBody) *DescribeSnapshotWarmupsResponse {
	s.Body = v
	return s
}

func (s *DescribeSnapshotWarmupsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
