// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeUserSlsProjectResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetProjectName(v []*string) *DescribeUserSlsProjectResponseBody
	GetProjectName() []*string
	SetRequestId(v string) *DescribeUserSlsProjectResponseBody
	GetRequestId() *string
}

type DescribeUserSlsProjectResponseBody struct {
	// The list of Simple Log Service (SLS) project names that match the specified conditions.
	ProjectName []*string `json:"ProjectName,omitempty" xml:"ProjectName,omitempty" type:"Repeated"`
	// The ID of the request.
	//
	// example:
	//
	// A87DBB05-653A-5E4B-B72B-5F4A1E07****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s DescribeUserSlsProjectResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeUserSlsProjectResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeUserSlsProjectResponseBody) GetProjectName() []*string {
	return s.ProjectName
}

func (s *DescribeUserSlsProjectResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeUserSlsProjectResponseBody) SetProjectName(v []*string) *DescribeUserSlsProjectResponseBody {
	s.ProjectName = v
	return s
}

func (s *DescribeUserSlsProjectResponseBody) SetRequestId(v string) *DescribeUserSlsProjectResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeUserSlsProjectResponseBody) Validate() error {
	return dara.Validate(s)
}
