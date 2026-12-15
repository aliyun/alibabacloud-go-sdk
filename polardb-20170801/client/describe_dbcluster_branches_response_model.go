// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeDBClusterBranchesResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DescribeDBClusterBranchesResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DescribeDBClusterBranchesResponse
	GetStatusCode() *int32
	SetBody(v *DescribeDBClusterBranchesResponseBody) *DescribeDBClusterBranchesResponse
	GetBody() *DescribeDBClusterBranchesResponseBody
}

type DescribeDBClusterBranchesResponse struct {
	Headers    map[string]*string                     `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                 `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DescribeDBClusterBranchesResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DescribeDBClusterBranchesResponse) String() string {
	return dara.Prettify(s)
}

func (s DescribeDBClusterBranchesResponse) GoString() string {
	return s.String()
}

func (s *DescribeDBClusterBranchesResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DescribeDBClusterBranchesResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DescribeDBClusterBranchesResponse) GetBody() *DescribeDBClusterBranchesResponseBody {
	return s.Body
}

func (s *DescribeDBClusterBranchesResponse) SetHeaders(v map[string]*string) *DescribeDBClusterBranchesResponse {
	s.Headers = v
	return s
}

func (s *DescribeDBClusterBranchesResponse) SetStatusCode(v int32) *DescribeDBClusterBranchesResponse {
	s.StatusCode = &v
	return s
}

func (s *DescribeDBClusterBranchesResponse) SetBody(v *DescribeDBClusterBranchesResponseBody) *DescribeDBClusterBranchesResponse {
	s.Body = v
	return s
}

func (s *DescribeDBClusterBranchesResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
