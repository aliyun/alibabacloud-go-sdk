// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeDBClusterBranchesResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetBranchEnabled(v bool) *DescribeDBClusterBranchesResponseBody
	GetBranchEnabled() *bool
	SetConnectionPoolDisabled(v bool) *DescribeDBClusterBranchesResponseBody
	GetConnectionPoolDisabled() *bool
	SetDBClusterId(v string) *DescribeDBClusterBranchesResponseBody
	GetDBClusterId() *string
	SetItems(v []*DescribeDBClusterBranchesResponseBodyItems) *DescribeDBClusterBranchesResponseBody
	GetItems() []*DescribeDBClusterBranchesResponseBodyItems
	SetPageNumber(v int32) *DescribeDBClusterBranchesResponseBody
	GetPageNumber() *int32
	SetPageSize(v int32) *DescribeDBClusterBranchesResponseBody
	GetPageSize() *int32
	SetRequestId(v string) *DescribeDBClusterBranchesResponseBody
	GetRequestId() *string
	SetStatus(v string) *DescribeDBClusterBranchesResponseBody
	GetStatus() *string
	SetTotalCount(v int64) *DescribeDBClusterBranchesResponseBody
	GetTotalCount() *int64
}

type DescribeDBClusterBranchesResponseBody struct {
	// Indicates whether the branch feature is enabled.
	//
	// example:
	//
	// true
	BranchEnabled *bool `json:"BranchEnabled,omitempty" xml:"BranchEnabled,omitempty"`
	// Indicates whether the proxy connection pool is disabled due to the branch feature.
	//
	// example:
	//
	// true
	ConnectionPoolDisabled *bool `json:"ConnectionPoolDisabled,omitempty" xml:"ConnectionPoolDisabled,omitempty"`
	// The ID of the PolarDB for MySQL cluster.
	//
	// example:
	//
	// pc-bp1example
	DBClusterId *string `json:"DBClusterId,omitempty" xml:"DBClusterId,omitempty"`
	// This field is returned only when StatusOnly is set to false. An empty array in list mode has a different meaning from the absence of this field in status mode.
	Items []*DescribeDBClusterBranchesResponseBodyItems `json:"Items,omitempty" xml:"Items,omitempty" type:"Repeated"`
	// This field is returned only in branch list mode. It is not returned in status query mode.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// This field is returned only in branch list mode. It is not returned in status query mode.
	//
	// example:
	//
	// 30
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The ID of the request.
	//
	// example:
	//
	// F45FFACC-8A34-4D8C-8D98-4313C73D3529
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The status of the branch feature. Valid values: ON, OFF, and UNKNOWN. ON indicates that the feature is enabled. OFF indicates that the feature is disabled. UNKNOWN indicates that the control status cannot be determined. The backend status is retained, and UNKNOWN is not converted to OFF.
	//
	// example:
	//
	// ON
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// This field is returned only in branch list mode. It is not returned in status query mode.
	//
	// example:
	//
	// 1
	TotalCount *int64 `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
}

func (s DescribeDBClusterBranchesResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeDBClusterBranchesResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeDBClusterBranchesResponseBody) GetBranchEnabled() *bool {
	return s.BranchEnabled
}

func (s *DescribeDBClusterBranchesResponseBody) GetConnectionPoolDisabled() *bool {
	return s.ConnectionPoolDisabled
}

func (s *DescribeDBClusterBranchesResponseBody) GetDBClusterId() *string {
	return s.DBClusterId
}

func (s *DescribeDBClusterBranchesResponseBody) GetItems() []*DescribeDBClusterBranchesResponseBodyItems {
	return s.Items
}

func (s *DescribeDBClusterBranchesResponseBody) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *DescribeDBClusterBranchesResponseBody) GetPageSize() *int32 {
	return s.PageSize
}

func (s *DescribeDBClusterBranchesResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeDBClusterBranchesResponseBody) GetStatus() *string {
	return s.Status
}

func (s *DescribeDBClusterBranchesResponseBody) GetTotalCount() *int64 {
	return s.TotalCount
}

func (s *DescribeDBClusterBranchesResponseBody) SetBranchEnabled(v bool) *DescribeDBClusterBranchesResponseBody {
	s.BranchEnabled = &v
	return s
}

func (s *DescribeDBClusterBranchesResponseBody) SetConnectionPoolDisabled(v bool) *DescribeDBClusterBranchesResponseBody {
	s.ConnectionPoolDisabled = &v
	return s
}

func (s *DescribeDBClusterBranchesResponseBody) SetDBClusterId(v string) *DescribeDBClusterBranchesResponseBody {
	s.DBClusterId = &v
	return s
}

func (s *DescribeDBClusterBranchesResponseBody) SetItems(v []*DescribeDBClusterBranchesResponseBodyItems) *DescribeDBClusterBranchesResponseBody {
	s.Items = v
	return s
}

func (s *DescribeDBClusterBranchesResponseBody) SetPageNumber(v int32) *DescribeDBClusterBranchesResponseBody {
	s.PageNumber = &v
	return s
}

func (s *DescribeDBClusterBranchesResponseBody) SetPageSize(v int32) *DescribeDBClusterBranchesResponseBody {
	s.PageSize = &v
	return s
}

func (s *DescribeDBClusterBranchesResponseBody) SetRequestId(v string) *DescribeDBClusterBranchesResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeDBClusterBranchesResponseBody) SetStatus(v string) *DescribeDBClusterBranchesResponseBody {
	s.Status = &v
	return s
}

func (s *DescribeDBClusterBranchesResponseBody) SetTotalCount(v int64) *DescribeDBClusterBranchesResponseBody {
	s.TotalCount = &v
	return s
}

func (s *DescribeDBClusterBranchesResponseBody) Validate() error {
	if s.Items != nil {
		for _, item := range s.Items {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeDBClusterBranchesResponseBodyItems struct {
	// The branch name. The name and letter case returned by the backend are retained.
	//
	// example:
	//
	// dev
	BranchName *string `json:"BranchName,omitempty" xml:"BranchName,omitempty"`
}

func (s DescribeDBClusterBranchesResponseBodyItems) String() string {
	return dara.Prettify(s)
}

func (s DescribeDBClusterBranchesResponseBodyItems) GoString() string {
	return s.String()
}

func (s *DescribeDBClusterBranchesResponseBodyItems) GetBranchName() *string {
	return s.BranchName
}

func (s *DescribeDBClusterBranchesResponseBodyItems) SetBranchName(v string) *DescribeDBClusterBranchesResponseBodyItems {
	s.BranchName = &v
	return s
}

func (s *DescribeDBClusterBranchesResponseBodyItems) Validate() error {
	return dara.Validate(s)
}
