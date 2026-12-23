// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeIspFlushCacheTaskResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCreateTime(v string) *DescribeIspFlushCacheTaskResponseBody
	GetCreateTime() *string
	SetCreateTimestamp(v int64) *DescribeIspFlushCacheTaskResponseBody
	GetCreateTimestamp() *int64
	SetDomainName(v string) *DescribeIspFlushCacheTaskResponseBody
	GetDomainName() *string
	SetFlushCacheResults(v []*DescribeIspFlushCacheTaskResponseBodyFlushCacheResults) *DescribeIspFlushCacheTaskResponseBody
	GetFlushCacheResults() []*DescribeIspFlushCacheTaskResponseBodyFlushCacheResults
	SetInstanceId(v string) *DescribeIspFlushCacheTaskResponseBody
	GetInstanceId() *string
	SetInstanceName(v string) *DescribeIspFlushCacheTaskResponseBody
	GetInstanceName() *string
	SetIsp(v string) *DescribeIspFlushCacheTaskResponseBody
	GetIsp() *string
	SetRequestId(v string) *DescribeIspFlushCacheTaskResponseBody
	GetRequestId() *string
	SetTaskId(v string) *DescribeIspFlushCacheTaskResponseBody
	GetTaskId() *string
	SetTaskStatus(v string) *DescribeIspFlushCacheTaskResponseBody
	GetTaskStatus() *string
}

type DescribeIspFlushCacheTaskResponseBody struct {
	// The time when the task was created. The time is displayed in UTC in the yyyy-MM-ddTHH:mmZ format.
	//
	// example:
	//
	// 2024-06-14T00:00Z
	CreateTime *string `json:"CreateTime,omitempty" xml:"CreateTime,omitempty"`
	// The timestamp of the task creation time in milliseconds.
	//
	// example:
	//
	// 1718323200000
	CreateTimestamp *int64 `json:"CreateTimestamp,omitempty" xml:"CreateTimestamp,omitempty"`
	// The domain name refreshed by the task.
	//
	// example:
	//
	// example.com
	DomainName *string `json:"DomainName,omitempty" xml:"DomainName,omitempty"`
	// The list of cache refresh results returned by region.
	FlushCacheResults []*DescribeIspFlushCacheTaskResponseBodyFlushCacheResults `json:"FlushCacheResults,omitempty" xml:"FlushCacheResults,omitempty" type:"Repeated"`
	// The ID of the cache refresh instance to which the task belongs.
	//
	// example:
	//
	// instance-123
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// The name of the cache refresh instance to which the task belongs.
	//
	// example:
	//
	// updated-name
	InstanceName *string `json:"InstanceName,omitempty" xml:"InstanceName,omitempty"`
	// The ISP refreshed by the task. A value of TELECOM indicates China Telecom.
	//
	// example:
	//
	// TELECOM
	Isp *string `json:"Isp,omitempty" xml:"Isp,omitempty"`
	// The unique request ID.
	//
	// example:
	//
	// 536E9CAD-DB30-4647-AC87-AA5CC38C5382
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The ID of the cache refresh task.
	//
	// example:
	//
	// 123
	TaskId *string `json:"TaskId,omitempty" xml:"TaskId,omitempty"`
	// The status of the task. Valid values: EXECUTING, SUCCESSFUL, and FAILED.
	//
	// example:
	//
	// EXECUTING
	TaskStatus *string `json:"TaskStatus,omitempty" xml:"TaskStatus,omitempty"`
}

func (s DescribeIspFlushCacheTaskResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeIspFlushCacheTaskResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeIspFlushCacheTaskResponseBody) GetCreateTime() *string {
	return s.CreateTime
}

func (s *DescribeIspFlushCacheTaskResponseBody) GetCreateTimestamp() *int64 {
	return s.CreateTimestamp
}

func (s *DescribeIspFlushCacheTaskResponseBody) GetDomainName() *string {
	return s.DomainName
}

func (s *DescribeIspFlushCacheTaskResponseBody) GetFlushCacheResults() []*DescribeIspFlushCacheTaskResponseBodyFlushCacheResults {
	return s.FlushCacheResults
}

func (s *DescribeIspFlushCacheTaskResponseBody) GetInstanceId() *string {
	return s.InstanceId
}

func (s *DescribeIspFlushCacheTaskResponseBody) GetInstanceName() *string {
	return s.InstanceName
}

func (s *DescribeIspFlushCacheTaskResponseBody) GetIsp() *string {
	return s.Isp
}

func (s *DescribeIspFlushCacheTaskResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeIspFlushCacheTaskResponseBody) GetTaskId() *string {
	return s.TaskId
}

func (s *DescribeIspFlushCacheTaskResponseBody) GetTaskStatus() *string {
	return s.TaskStatus
}

func (s *DescribeIspFlushCacheTaskResponseBody) SetCreateTime(v string) *DescribeIspFlushCacheTaskResponseBody {
	s.CreateTime = &v
	return s
}

func (s *DescribeIspFlushCacheTaskResponseBody) SetCreateTimestamp(v int64) *DescribeIspFlushCacheTaskResponseBody {
	s.CreateTimestamp = &v
	return s
}

func (s *DescribeIspFlushCacheTaskResponseBody) SetDomainName(v string) *DescribeIspFlushCacheTaskResponseBody {
	s.DomainName = &v
	return s
}

func (s *DescribeIspFlushCacheTaskResponseBody) SetFlushCacheResults(v []*DescribeIspFlushCacheTaskResponseBodyFlushCacheResults) *DescribeIspFlushCacheTaskResponseBody {
	s.FlushCacheResults = v
	return s
}

func (s *DescribeIspFlushCacheTaskResponseBody) SetInstanceId(v string) *DescribeIspFlushCacheTaskResponseBody {
	s.InstanceId = &v
	return s
}

func (s *DescribeIspFlushCacheTaskResponseBody) SetInstanceName(v string) *DescribeIspFlushCacheTaskResponseBody {
	s.InstanceName = &v
	return s
}

func (s *DescribeIspFlushCacheTaskResponseBody) SetIsp(v string) *DescribeIspFlushCacheTaskResponseBody {
	s.Isp = &v
	return s
}

func (s *DescribeIspFlushCacheTaskResponseBody) SetRequestId(v string) *DescribeIspFlushCacheTaskResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeIspFlushCacheTaskResponseBody) SetTaskId(v string) *DescribeIspFlushCacheTaskResponseBody {
	s.TaskId = &v
	return s
}

func (s *DescribeIspFlushCacheTaskResponseBody) SetTaskStatus(v string) *DescribeIspFlushCacheTaskResponseBody {
	s.TaskStatus = &v
	return s
}

func (s *DescribeIspFlushCacheTaskResponseBody) Validate() error {
	if s.FlushCacheResults != nil {
		for _, item := range s.FlushCacheResults {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeIspFlushCacheTaskResponseBodyFlushCacheResults struct {
	// The list of DNS node refresh results in the region.
	DnsNodes []*DescribeIspFlushCacheTaskResponseBodyFlushCacheResultsDnsNodes `json:"DnsNodes,omitempty" xml:"DnsNodes,omitempty" type:"Repeated"`
	// The province to which the DNS node belongs.
	//
	// example:
	//
	// Zhejiang Province
	Province *string `json:"Province,omitempty" xml:"Province,omitempty"`
}

func (s DescribeIspFlushCacheTaskResponseBodyFlushCacheResults) String() string {
	return dara.Prettify(s)
}

func (s DescribeIspFlushCacheTaskResponseBodyFlushCacheResults) GoString() string {
	return s.String()
}

func (s *DescribeIspFlushCacheTaskResponseBodyFlushCacheResults) GetDnsNodes() []*DescribeIspFlushCacheTaskResponseBodyFlushCacheResultsDnsNodes {
	return s.DnsNodes
}

func (s *DescribeIspFlushCacheTaskResponseBodyFlushCacheResults) GetProvince() *string {
	return s.Province
}

func (s *DescribeIspFlushCacheTaskResponseBodyFlushCacheResults) SetDnsNodes(v []*DescribeIspFlushCacheTaskResponseBodyFlushCacheResultsDnsNodes) *DescribeIspFlushCacheTaskResponseBodyFlushCacheResults {
	s.DnsNodes = v
	return s
}

func (s *DescribeIspFlushCacheTaskResponseBodyFlushCacheResults) SetProvince(v string) *DescribeIspFlushCacheTaskResponseBodyFlushCacheResults {
	s.Province = &v
	return s
}

func (s *DescribeIspFlushCacheTaskResponseBodyFlushCacheResults) Validate() error {
	if s.DnsNodes != nil {
		for _, item := range s.DnsNodes {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeIspFlushCacheTaskResponseBodyFlushCacheResultsDnsNodes struct {
	// The list of DNS records returned by the DNS node.
	Answers []*DescribeIspFlushCacheTaskResponseBodyFlushCacheResultsDnsNodesAnswers `json:"Answers,omitempty" xml:"Answers,omitempty" type:"Repeated"`
	// The IP address of the DNS node.
	//
	// example:
	//
	// 192.0.2.1
	NodeIp *string `json:"NodeIp,omitempty" xml:"NodeIp,omitempty"`
	// The name of the ISP to which the DNS node belongs.
	//
	// example:
	//
	// China Telecom
	SpName *string `json:"SpName,omitempty" xml:"SpName,omitempty"`
	// The cache refresh status of the DNS node.
	//
	// example:
	//
	// NOERROR
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
}

func (s DescribeIspFlushCacheTaskResponseBodyFlushCacheResultsDnsNodes) String() string {
	return dara.Prettify(s)
}

func (s DescribeIspFlushCacheTaskResponseBodyFlushCacheResultsDnsNodes) GoString() string {
	return s.String()
}

func (s *DescribeIspFlushCacheTaskResponseBodyFlushCacheResultsDnsNodes) GetAnswers() []*DescribeIspFlushCacheTaskResponseBodyFlushCacheResultsDnsNodesAnswers {
	return s.Answers
}

func (s *DescribeIspFlushCacheTaskResponseBodyFlushCacheResultsDnsNodes) GetNodeIp() *string {
	return s.NodeIp
}

func (s *DescribeIspFlushCacheTaskResponseBodyFlushCacheResultsDnsNodes) GetSpName() *string {
	return s.SpName
}

func (s *DescribeIspFlushCacheTaskResponseBodyFlushCacheResultsDnsNodes) GetStatus() *string {
	return s.Status
}

func (s *DescribeIspFlushCacheTaskResponseBodyFlushCacheResultsDnsNodes) SetAnswers(v []*DescribeIspFlushCacheTaskResponseBodyFlushCacheResultsDnsNodesAnswers) *DescribeIspFlushCacheTaskResponseBodyFlushCacheResultsDnsNodes {
	s.Answers = v
	return s
}

func (s *DescribeIspFlushCacheTaskResponseBodyFlushCacheResultsDnsNodes) SetNodeIp(v string) *DescribeIspFlushCacheTaskResponseBodyFlushCacheResultsDnsNodes {
	s.NodeIp = &v
	return s
}

func (s *DescribeIspFlushCacheTaskResponseBodyFlushCacheResultsDnsNodes) SetSpName(v string) *DescribeIspFlushCacheTaskResponseBodyFlushCacheResultsDnsNodes {
	s.SpName = &v
	return s
}

func (s *DescribeIspFlushCacheTaskResponseBodyFlushCacheResultsDnsNodes) SetStatus(v string) *DescribeIspFlushCacheTaskResponseBodyFlushCacheResultsDnsNodes {
	s.Status = &v
	return s
}

func (s *DescribeIspFlushCacheTaskResponseBodyFlushCacheResultsDnsNodes) Validate() error {
	if s.Answers != nil {
		for _, item := range s.Answers {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeIspFlushCacheTaskResponseBodyFlushCacheResultsDnsNodesAnswers struct {
	// The domain name of the DNS record.
	//
	// example:
	//
	// example.com
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The value of the DNS record.
	//
	// example:
	//
	// 192.0.2.1
	Record *string `json:"Record,omitempty" xml:"Record,omitempty"`
	// The TTL of the DNS record, in seconds.
	//
	// example:
	//
	// 600
	Ttl *int64 `json:"Ttl,omitempty" xml:"Ttl,omitempty"`
	// The type of the DNS record, such as an A record.
	//
	// example:
	//
	// A
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s DescribeIspFlushCacheTaskResponseBodyFlushCacheResultsDnsNodesAnswers) String() string {
	return dara.Prettify(s)
}

func (s DescribeIspFlushCacheTaskResponseBodyFlushCacheResultsDnsNodesAnswers) GoString() string {
	return s.String()
}

func (s *DescribeIspFlushCacheTaskResponseBodyFlushCacheResultsDnsNodesAnswers) GetName() *string {
	return s.Name
}

func (s *DescribeIspFlushCacheTaskResponseBodyFlushCacheResultsDnsNodesAnswers) GetRecord() *string {
	return s.Record
}

func (s *DescribeIspFlushCacheTaskResponseBodyFlushCacheResultsDnsNodesAnswers) GetTtl() *int64 {
	return s.Ttl
}

func (s *DescribeIspFlushCacheTaskResponseBodyFlushCacheResultsDnsNodesAnswers) GetType() *string {
	return s.Type
}

func (s *DescribeIspFlushCacheTaskResponseBodyFlushCacheResultsDnsNodesAnswers) SetName(v string) *DescribeIspFlushCacheTaskResponseBodyFlushCacheResultsDnsNodesAnswers {
	s.Name = &v
	return s
}

func (s *DescribeIspFlushCacheTaskResponseBodyFlushCacheResultsDnsNodesAnswers) SetRecord(v string) *DescribeIspFlushCacheTaskResponseBodyFlushCacheResultsDnsNodesAnswers {
	s.Record = &v
	return s
}

func (s *DescribeIspFlushCacheTaskResponseBodyFlushCacheResultsDnsNodesAnswers) SetTtl(v int64) *DescribeIspFlushCacheTaskResponseBodyFlushCacheResultsDnsNodesAnswers {
	s.Ttl = &v
	return s
}

func (s *DescribeIspFlushCacheTaskResponseBodyFlushCacheResultsDnsNodesAnswers) SetType(v string) *DescribeIspFlushCacheTaskResponseBodyFlushCacheResultsDnsNodesAnswers {
	s.Type = &v
	return s
}

func (s *DescribeIspFlushCacheTaskResponseBodyFlushCacheResultsDnsNodesAnswers) Validate() error {
	return dara.Validate(s)
}
