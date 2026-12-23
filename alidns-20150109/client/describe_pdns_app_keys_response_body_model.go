// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribePdnsAppKeysResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAppKeys(v []*DescribePdnsAppKeysResponseBodyAppKeys) *DescribePdnsAppKeysResponseBody
	GetAppKeys() []*DescribePdnsAppKeysResponseBodyAppKeys
	SetRequestId(v string) *DescribePdnsAppKeysResponseBody
	GetRequestId() *string
}

type DescribePdnsAppKeysResponseBody struct {
	// The list of Public DNS AppKeys.
	AppKeys []*DescribePdnsAppKeysResponseBodyAppKeys `json:"AppKeys,omitempty" xml:"AppKeys,omitempty" type:"Repeated"`
	// The ID of the request.
	//
	// example:
	//
	// 536E9CAD-DB30-4647-AC87-AA5CC38C5382
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s DescribePdnsAppKeysResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribePdnsAppKeysResponseBody) GoString() string {
	return s.String()
}

func (s *DescribePdnsAppKeysResponseBody) GetAppKeys() []*DescribePdnsAppKeysResponseBodyAppKeys {
	return s.AppKeys
}

func (s *DescribePdnsAppKeysResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribePdnsAppKeysResponseBody) SetAppKeys(v []*DescribePdnsAppKeysResponseBodyAppKeys) *DescribePdnsAppKeysResponseBody {
	s.AppKeys = v
	return s
}

func (s *DescribePdnsAppKeysResponseBody) SetRequestId(v string) *DescribePdnsAppKeysResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribePdnsAppKeysResponseBody) Validate() error {
	if s.AppKeys != nil {
		for _, item := range s.AppKeys {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribePdnsAppKeysResponseBodyAppKeys struct {
	// The ID of the Public DNS AppKey.
	//
	// example:
	//
	// 123456_789012
	AppKeyId *string `json:"AppKeyId,omitempty" xml:"AppKeyId,omitempty"`
	// The list of edge DNS clusters bound to the AppKey.
	BindEdgeDnsClusters []*DescribePdnsAppKeysResponseBodyAppKeysBindEdgeDnsClusters `json:"BindEdgeDnsClusters,omitempty" xml:"BindEdgeDnsClusters,omitempty" type:"Repeated"`
	// The time when the AppKey was created. The time is displayed in UTC+8 in the yyyy-MM-dd HH:mm:ss format.
	//
	// example:
	//
	// 2024-06-14 08:00:00
	CreateDate *string `json:"CreateDate,omitempty" xml:"CreateDate,omitempty"`
	// The time when the AppKey was created, represented as a timestamp in milliseconds.
	//
	// example:
	//
	// 1527690629357
	CreateTimestamp *int64 `json:"CreateTimestamp,omitempty" xml:"CreateTimestamp,omitempty"`
	// The remark entered when the AppKey was created or modified.
	//
	// example:
	//
	// Test remark
	Remark *string `json:"Remark,omitempty" xml:"Remark,omitempty"`
	// The status of the AppKey. Valid values: OPENED: enabled. CLOSED: disabled.
	//
	// example:
	//
	// OPENED
	State *string `json:"State,omitempty" xml:"State,omitempty"`
}

func (s DescribePdnsAppKeysResponseBodyAppKeys) String() string {
	return dara.Prettify(s)
}

func (s DescribePdnsAppKeysResponseBodyAppKeys) GoString() string {
	return s.String()
}

func (s *DescribePdnsAppKeysResponseBodyAppKeys) GetAppKeyId() *string {
	return s.AppKeyId
}

func (s *DescribePdnsAppKeysResponseBodyAppKeys) GetBindEdgeDnsClusters() []*DescribePdnsAppKeysResponseBodyAppKeysBindEdgeDnsClusters {
	return s.BindEdgeDnsClusters
}

func (s *DescribePdnsAppKeysResponseBodyAppKeys) GetCreateDate() *string {
	return s.CreateDate
}

func (s *DescribePdnsAppKeysResponseBodyAppKeys) GetCreateTimestamp() *int64 {
	return s.CreateTimestamp
}

func (s *DescribePdnsAppKeysResponseBodyAppKeys) GetRemark() *string {
	return s.Remark
}

func (s *DescribePdnsAppKeysResponseBodyAppKeys) GetState() *string {
	return s.State
}

func (s *DescribePdnsAppKeysResponseBodyAppKeys) SetAppKeyId(v string) *DescribePdnsAppKeysResponseBodyAppKeys {
	s.AppKeyId = &v
	return s
}

func (s *DescribePdnsAppKeysResponseBodyAppKeys) SetBindEdgeDnsClusters(v []*DescribePdnsAppKeysResponseBodyAppKeysBindEdgeDnsClusters) *DescribePdnsAppKeysResponseBodyAppKeys {
	s.BindEdgeDnsClusters = v
	return s
}

func (s *DescribePdnsAppKeysResponseBodyAppKeys) SetCreateDate(v string) *DescribePdnsAppKeysResponseBodyAppKeys {
	s.CreateDate = &v
	return s
}

func (s *DescribePdnsAppKeysResponseBodyAppKeys) SetCreateTimestamp(v int64) *DescribePdnsAppKeysResponseBodyAppKeys {
	s.CreateTimestamp = &v
	return s
}

func (s *DescribePdnsAppKeysResponseBodyAppKeys) SetRemark(v string) *DescribePdnsAppKeysResponseBodyAppKeys {
	s.Remark = &v
	return s
}

func (s *DescribePdnsAppKeysResponseBodyAppKeys) SetState(v string) *DescribePdnsAppKeysResponseBodyAppKeys {
	s.State = &v
	return s
}

func (s *DescribePdnsAppKeysResponseBodyAppKeys) Validate() error {
	if s.BindEdgeDnsClusters != nil {
		for _, item := range s.BindEdgeDnsClusters {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribePdnsAppKeysResponseBodyAppKeysBindEdgeDnsClusters struct {
	// The ID of the edge DNS cluster.
	//
	// example:
	//
	// cluster1
	ClusterId *string `json:"ClusterId,omitempty" xml:"ClusterId,omitempty"`
	// The name of the edge DNS cluster.
	//
	// example:
	//
	// dns-cluster-example
	ClusterName *string `json:"ClusterName,omitempty" xml:"ClusterName,omitempty"`
	// The ID of the user to which the edge DNS cluster belongs.
	//
	// example:
	//
	// 1
	ClusterUserId *string `json:"ClusterUserId,omitempty" xml:"ClusterUserId,omitempty"`
}

func (s DescribePdnsAppKeysResponseBodyAppKeysBindEdgeDnsClusters) String() string {
	return dara.Prettify(s)
}

func (s DescribePdnsAppKeysResponseBodyAppKeysBindEdgeDnsClusters) GoString() string {
	return s.String()
}

func (s *DescribePdnsAppKeysResponseBodyAppKeysBindEdgeDnsClusters) GetClusterId() *string {
	return s.ClusterId
}

func (s *DescribePdnsAppKeysResponseBodyAppKeysBindEdgeDnsClusters) GetClusterName() *string {
	return s.ClusterName
}

func (s *DescribePdnsAppKeysResponseBodyAppKeysBindEdgeDnsClusters) GetClusterUserId() *string {
	return s.ClusterUserId
}

func (s *DescribePdnsAppKeysResponseBodyAppKeysBindEdgeDnsClusters) SetClusterId(v string) *DescribePdnsAppKeysResponseBodyAppKeysBindEdgeDnsClusters {
	s.ClusterId = &v
	return s
}

func (s *DescribePdnsAppKeysResponseBodyAppKeysBindEdgeDnsClusters) SetClusterName(v string) *DescribePdnsAppKeysResponseBodyAppKeysBindEdgeDnsClusters {
	s.ClusterName = &v
	return s
}

func (s *DescribePdnsAppKeysResponseBodyAppKeysBindEdgeDnsClusters) SetClusterUserId(v string) *DescribePdnsAppKeysResponseBodyAppKeysBindEdgeDnsClusters {
	s.ClusterUserId = &v
	return s
}

func (s *DescribePdnsAppKeysResponseBodyAppKeysBindEdgeDnsClusters) Validate() error {
	return dara.Validate(s)
}
