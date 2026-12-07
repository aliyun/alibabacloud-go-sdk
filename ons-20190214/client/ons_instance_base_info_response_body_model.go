// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iOnsInstanceBaseInfoResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetInstanceBaseInfo(v *OnsInstanceBaseInfoResponseBodyInstanceBaseInfo) *OnsInstanceBaseInfoResponseBody
	GetInstanceBaseInfo() *OnsInstanceBaseInfoResponseBodyInstanceBaseInfo
	SetRequestId(v string) *OnsInstanceBaseInfoResponseBody
	GetRequestId() *string
}

type OnsInstanceBaseInfoResponseBody struct {
	// The instance information object.
	InstanceBaseInfo *OnsInstanceBaseInfoResponseBodyInstanceBaseInfo `json:"InstanceBaseInfo,omitempty" xml:"InstanceBaseInfo,omitempty" type:"Struct"`
	// The common parameter. The ID of each request is unique and can be used for troubleshooting and locating issues.
	//
	// example:
	//
	// 6CC46974-65E8-4C20-AB07-D20D102E****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s OnsInstanceBaseInfoResponseBody) String() string {
	return dara.Prettify(s)
}

func (s OnsInstanceBaseInfoResponseBody) GoString() string {
	return s.String()
}

func (s *OnsInstanceBaseInfoResponseBody) GetInstanceBaseInfo() *OnsInstanceBaseInfoResponseBodyInstanceBaseInfo {
	return s.InstanceBaseInfo
}

func (s *OnsInstanceBaseInfoResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *OnsInstanceBaseInfoResponseBody) SetInstanceBaseInfo(v *OnsInstanceBaseInfoResponseBodyInstanceBaseInfo) *OnsInstanceBaseInfoResponseBody {
	s.InstanceBaseInfo = v
	return s
}

func (s *OnsInstanceBaseInfoResponseBody) SetRequestId(v string) *OnsInstanceBaseInfoResponseBody {
	s.RequestId = &v
	return s
}

func (s *OnsInstanceBaseInfoResponseBody) Validate() error {
	if s.InstanceBaseInfo != nil {
		if err := s.InstanceBaseInfo.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type OnsInstanceBaseInfoResponseBodyInstanceBaseInfo struct {
	// The time when the instance was created.
	//
	// The value of this parameter is a UNIX timestamp in milliseconds.
	//
	// example:
	//
	// 1570701259403
	CreateTime *string `json:"CreateTime,omitempty" xml:"CreateTime,omitempty"`
	// The endpoints for different protocols.
	Endpoints *OnsInstanceBaseInfoResponseBodyInstanceBaseInfoEndpoints `json:"Endpoints,omitempty" xml:"Endpoints,omitempty" type:"Struct"`
	// Specifies whether the instance has a namespace. Valid values:
	//
	// - **true**: The instance has an independent namespace. Resource names must be unique within the instance but can be duplicated across instances.
	//
	// - **false**: The instance does not have an independent namespace. Resource names must be globally unique within and across instances.
	//
	// example:
	//
	// true
	IndependentNaming *bool `json:"IndependentNaming,omitempty" xml:"IndependentNaming,omitempty"`
	// The instance ID.
	//
	// example:
	//
	// MQ_INST_138015630679****_BAAy1Hac
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// The name of the instance.
	//
	// The name must be 3 to 64 characters in length and can contain letters, digits, hyphens (-), and underscores (_).
	//
	// example:
	//
	// test
	InstanceName *string `json:"InstanceName,omitempty" xml:"InstanceName,omitempty"`
	// The instance status. Valid values:
	//
	// - **0**: The Enterprise Platinum Edition instance is in deployment.
	//
	// - **2**: The standard instance has an overdue payment.
	//
	// - **5**: The standard instance or Enterprise Platinum Edition instance is running.
	//
	// - **7**: The Enterprise Platinum Edition instance is being upgraded and is active.
	//
	// example:
	//
	// 5
	InstanceStatus *int32 `json:"InstanceStatus,omitempty" xml:"InstanceStatus,omitempty"`
	// The type of the instance. Valid values:
	//
	// - **1**: standard (pay-as-you-go) instance
	//
	// - **2**: Enterprise Platinum Edition (subscription) instance
	//
	// For more information about the instance types and specifications of ApsaraMQ for RocketMQ, see [Instance specifications](https://help.aliyun.com/document_detail/185261.html).
	//
	// example:
	//
	// 2
	InstanceType *int32 `json:"InstanceType,omitempty" xml:"InstanceType,omitempty"`
	// The maximum transactions per second (TPS) for sending and receiving messages. Valid values:
	//
	// 5000, 10000, 20000, 50000, 100000, 200000, 300000, 500000, 800000, and 1000000.
	//
	// For more information, see the buy page.
	//
	// > This parameter applies only to ApsaraMQ for RocketMQ Enterprise Platinum Edition instances.
	//
	// example:
	//
	// 10000
	MaxTps *int64 `json:"MaxTps,omitempty" xml:"MaxTps,omitempty"`
	// The expiration time of the Enterprise Platinum Edition instance.
	//
	// example:
	//
	// 1603555200000
	ReleaseTime *int64 `json:"ReleaseTime,omitempty" xml:"ReleaseTime,omitempty"`
	// The remarks.
	//
	// example:
	//
	// ons-cn-m7r1r5f****
	Remark *string `json:"Remark,omitempty" xml:"Remark,omitempty"`
	// Specifies whether the classic network is supported. Valid values:
	//
	// 0: Unknown
	//
	// 1: Supported
	//
	// 2: Not supported
	//
	// example:
	//
	// 2
	SupportClassic *int32 `json:"SupportClassic,omitempty" xml:"SupportClassic,omitempty"`
	// The maximum number of topics that can be created in the instance. Valid values:
	//
	// 25, 50, 100, 300, and 500.
	//
	// > This parameter applies only to ApsaraMQ for RocketMQ Enterprise Platinum Edition instances.
	//
	// example:
	//
	// 50
	TopicCapacity *int32 `json:"TopicCapacity,omitempty" xml:"TopicCapacity,omitempty"`
	// The commodity ID of the instance.
	//
	// example:
	//
	// ons-cn-m7r1r5f****
	SpInstanceId *string `json:"spInstanceId,omitempty" xml:"spInstanceId,omitempty"`
	// The sales type of the instance.
	//
	// example:
	//
	// 1
	SpInstanceType *int32 `json:"spInstanceType,omitempty" xml:"spInstanceType,omitempty"`
}

func (s OnsInstanceBaseInfoResponseBodyInstanceBaseInfo) String() string {
	return dara.Prettify(s)
}

func (s OnsInstanceBaseInfoResponseBodyInstanceBaseInfo) GoString() string {
	return s.String()
}

func (s *OnsInstanceBaseInfoResponseBodyInstanceBaseInfo) GetCreateTime() *string {
	return s.CreateTime
}

func (s *OnsInstanceBaseInfoResponseBodyInstanceBaseInfo) GetEndpoints() *OnsInstanceBaseInfoResponseBodyInstanceBaseInfoEndpoints {
	return s.Endpoints
}

func (s *OnsInstanceBaseInfoResponseBodyInstanceBaseInfo) GetIndependentNaming() *bool {
	return s.IndependentNaming
}

func (s *OnsInstanceBaseInfoResponseBodyInstanceBaseInfo) GetInstanceId() *string {
	return s.InstanceId
}

func (s *OnsInstanceBaseInfoResponseBodyInstanceBaseInfo) GetInstanceName() *string {
	return s.InstanceName
}

func (s *OnsInstanceBaseInfoResponseBodyInstanceBaseInfo) GetInstanceStatus() *int32 {
	return s.InstanceStatus
}

func (s *OnsInstanceBaseInfoResponseBodyInstanceBaseInfo) GetInstanceType() *int32 {
	return s.InstanceType
}

func (s *OnsInstanceBaseInfoResponseBodyInstanceBaseInfo) GetMaxTps() *int64 {
	return s.MaxTps
}

func (s *OnsInstanceBaseInfoResponseBodyInstanceBaseInfo) GetReleaseTime() *int64 {
	return s.ReleaseTime
}

func (s *OnsInstanceBaseInfoResponseBodyInstanceBaseInfo) GetRemark() *string {
	return s.Remark
}

func (s *OnsInstanceBaseInfoResponseBodyInstanceBaseInfo) GetSupportClassic() *int32 {
	return s.SupportClassic
}

func (s *OnsInstanceBaseInfoResponseBodyInstanceBaseInfo) GetTopicCapacity() *int32 {
	return s.TopicCapacity
}

func (s *OnsInstanceBaseInfoResponseBodyInstanceBaseInfo) GetSpInstanceId() *string {
	return s.SpInstanceId
}

func (s *OnsInstanceBaseInfoResponseBodyInstanceBaseInfo) GetSpInstanceType() *int32 {
	return s.SpInstanceType
}

func (s *OnsInstanceBaseInfoResponseBodyInstanceBaseInfo) SetCreateTime(v string) *OnsInstanceBaseInfoResponseBodyInstanceBaseInfo {
	s.CreateTime = &v
	return s
}

func (s *OnsInstanceBaseInfoResponseBodyInstanceBaseInfo) SetEndpoints(v *OnsInstanceBaseInfoResponseBodyInstanceBaseInfoEndpoints) *OnsInstanceBaseInfoResponseBodyInstanceBaseInfo {
	s.Endpoints = v
	return s
}

func (s *OnsInstanceBaseInfoResponseBodyInstanceBaseInfo) SetIndependentNaming(v bool) *OnsInstanceBaseInfoResponseBodyInstanceBaseInfo {
	s.IndependentNaming = &v
	return s
}

func (s *OnsInstanceBaseInfoResponseBodyInstanceBaseInfo) SetInstanceId(v string) *OnsInstanceBaseInfoResponseBodyInstanceBaseInfo {
	s.InstanceId = &v
	return s
}

func (s *OnsInstanceBaseInfoResponseBodyInstanceBaseInfo) SetInstanceName(v string) *OnsInstanceBaseInfoResponseBodyInstanceBaseInfo {
	s.InstanceName = &v
	return s
}

func (s *OnsInstanceBaseInfoResponseBodyInstanceBaseInfo) SetInstanceStatus(v int32) *OnsInstanceBaseInfoResponseBodyInstanceBaseInfo {
	s.InstanceStatus = &v
	return s
}

func (s *OnsInstanceBaseInfoResponseBodyInstanceBaseInfo) SetInstanceType(v int32) *OnsInstanceBaseInfoResponseBodyInstanceBaseInfo {
	s.InstanceType = &v
	return s
}

func (s *OnsInstanceBaseInfoResponseBodyInstanceBaseInfo) SetMaxTps(v int64) *OnsInstanceBaseInfoResponseBodyInstanceBaseInfo {
	s.MaxTps = &v
	return s
}

func (s *OnsInstanceBaseInfoResponseBodyInstanceBaseInfo) SetReleaseTime(v int64) *OnsInstanceBaseInfoResponseBodyInstanceBaseInfo {
	s.ReleaseTime = &v
	return s
}

func (s *OnsInstanceBaseInfoResponseBodyInstanceBaseInfo) SetRemark(v string) *OnsInstanceBaseInfoResponseBodyInstanceBaseInfo {
	s.Remark = &v
	return s
}

func (s *OnsInstanceBaseInfoResponseBodyInstanceBaseInfo) SetSupportClassic(v int32) *OnsInstanceBaseInfoResponseBodyInstanceBaseInfo {
	s.SupportClassic = &v
	return s
}

func (s *OnsInstanceBaseInfoResponseBodyInstanceBaseInfo) SetTopicCapacity(v int32) *OnsInstanceBaseInfoResponseBodyInstanceBaseInfo {
	s.TopicCapacity = &v
	return s
}

func (s *OnsInstanceBaseInfoResponseBodyInstanceBaseInfo) SetSpInstanceId(v string) *OnsInstanceBaseInfoResponseBodyInstanceBaseInfo {
	s.SpInstanceId = &v
	return s
}

func (s *OnsInstanceBaseInfoResponseBodyInstanceBaseInfo) SetSpInstanceType(v int32) *OnsInstanceBaseInfoResponseBodyInstanceBaseInfo {
	s.SpInstanceType = &v
	return s
}

func (s *OnsInstanceBaseInfoResponseBodyInstanceBaseInfo) Validate() error {
	if s.Endpoints != nil {
		if err := s.Endpoints.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type OnsInstanceBaseInfoResponseBodyInstanceBaseInfoEndpoints struct {
	// The internal endpoint for the HTTP protocol.
	//
	// example:
	//
	// http://138015630679****.mqrest.cn-chengdu-internal.aliyuncs.com
	HttpInternalEndpoint *string `json:"HttpInternalEndpoint,omitempty" xml:"HttpInternalEndpoint,omitempty"`
	// The public endpoint for the HTTP protocol.
	//
	// example:
	//
	// http://138015630679****.mqrest.cn-chengdu.aliyuncs.com
	HttpInternetEndpoint *string `json:"HttpInternetEndpoint,omitempty" xml:"HttpInternetEndpoint,omitempty"`
	// The public endpoint for the HTTPS protocol.
	//
	// example:
	//
	// https://138015630679****.mqrest.cn-chengdu.aliyuncs.com
	HttpInternetSecureEndpoint *string `json:"HttpInternetSecureEndpoint,omitempty" xml:"HttpInternetSecureEndpoint,omitempty"`
	// The internal endpoint for the TCP protocol.
	//
	// example:
	//
	// http://MQ_INST_138015630679****_BAAy1Hac.cn-chengdu.mq-internal.aliyuncs.com:8080
	TcpEndpoint *string `json:"TcpEndpoint,omitempty" xml:"TcpEndpoint,omitempty"`
	// The public endpoint for the TCP protocol.
	//
	// - Only instances in the China (Chengdu), China (Qingdao), or China (Shenzhen) region support public endpoints for the TCP protocol.
	//
	// - To use a public endpoint for the TCP protocol, you must upgrade the client SDK to the corresponding version:
	//
	//      - TCP SDK for Java: version 2.0.0.Final or later. For more information, see [Release notes for TCP SDK for Java](https://help.aliyun.com/document_detail/325569.html).
	//
	//      - TCP SDK for C++: version 3.0.0 or later. For more information, see [Release notes for TCP SDK for C++](https://help.aliyun.com/document_detail/325570.html).
	//
	// - You are charged for Internet traffic when you use a public endpoint for the TCP protocol. For more information about billing, see [Internet traffic fees](https://help.aliyun.com/document_detail/325571.html).
	//
	// example:
	//
	// http://MQ_INST_138015630679****_BAAy1Hac.mq.cn-chengdu.aliyuncs.com:80
	TcpInternetEndpoint *string `json:"TcpInternetEndpoint,omitempty" xml:"TcpInternetEndpoint,omitempty"`
}

func (s OnsInstanceBaseInfoResponseBodyInstanceBaseInfoEndpoints) String() string {
	return dara.Prettify(s)
}

func (s OnsInstanceBaseInfoResponseBodyInstanceBaseInfoEndpoints) GoString() string {
	return s.String()
}

func (s *OnsInstanceBaseInfoResponseBodyInstanceBaseInfoEndpoints) GetHttpInternalEndpoint() *string {
	return s.HttpInternalEndpoint
}

func (s *OnsInstanceBaseInfoResponseBodyInstanceBaseInfoEndpoints) GetHttpInternetEndpoint() *string {
	return s.HttpInternetEndpoint
}

func (s *OnsInstanceBaseInfoResponseBodyInstanceBaseInfoEndpoints) GetHttpInternetSecureEndpoint() *string {
	return s.HttpInternetSecureEndpoint
}

func (s *OnsInstanceBaseInfoResponseBodyInstanceBaseInfoEndpoints) GetTcpEndpoint() *string {
	return s.TcpEndpoint
}

func (s *OnsInstanceBaseInfoResponseBodyInstanceBaseInfoEndpoints) GetTcpInternetEndpoint() *string {
	return s.TcpInternetEndpoint
}

func (s *OnsInstanceBaseInfoResponseBodyInstanceBaseInfoEndpoints) SetHttpInternalEndpoint(v string) *OnsInstanceBaseInfoResponseBodyInstanceBaseInfoEndpoints {
	s.HttpInternalEndpoint = &v
	return s
}

func (s *OnsInstanceBaseInfoResponseBodyInstanceBaseInfoEndpoints) SetHttpInternetEndpoint(v string) *OnsInstanceBaseInfoResponseBodyInstanceBaseInfoEndpoints {
	s.HttpInternetEndpoint = &v
	return s
}

func (s *OnsInstanceBaseInfoResponseBodyInstanceBaseInfoEndpoints) SetHttpInternetSecureEndpoint(v string) *OnsInstanceBaseInfoResponseBodyInstanceBaseInfoEndpoints {
	s.HttpInternetSecureEndpoint = &v
	return s
}

func (s *OnsInstanceBaseInfoResponseBodyInstanceBaseInfoEndpoints) SetTcpEndpoint(v string) *OnsInstanceBaseInfoResponseBodyInstanceBaseInfoEndpoints {
	s.TcpEndpoint = &v
	return s
}

func (s *OnsInstanceBaseInfoResponseBodyInstanceBaseInfoEndpoints) SetTcpInternetEndpoint(v string) *OnsInstanceBaseInfoResponseBodyInstanceBaseInfoEndpoints {
	s.TcpInternetEndpoint = &v
	return s
}

func (s *OnsInstanceBaseInfoResponseBodyInstanceBaseInfoEndpoints) Validate() error {
	return dara.Validate(s)
}
