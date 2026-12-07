// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeTopKeysResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *DescribeTopKeysResponseBody
	GetCode() *string
	SetData(v *DescribeTopKeysResponseBodyData) *DescribeTopKeysResponseBody
	GetData() *DescribeTopKeysResponseBodyData
	SetMessage(v string) *DescribeTopKeysResponseBody
	GetMessage() *string
	SetRequestId(v string) *DescribeTopKeysResponseBody
	GetRequestId() *string
	SetSuccess(v string) *DescribeTopKeysResponseBody
	GetSuccess() *string
}

type DescribeTopKeysResponseBody struct {
	// example:
	//
	// 200
	Code *string                          `json:"Code,omitempty" xml:"Code,omitempty"`
	Data *DescribeTopKeysResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// example:
	//
	// Successful
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// example:
	//
	// A1B2C3D4-5678-9012-3456-7890ABCDEF12
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// example:
	//
	// true
	Success *string `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s DescribeTopKeysResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeTopKeysResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeTopKeysResponseBody) GetCode() *string {
	return s.Code
}

func (s *DescribeTopKeysResponseBody) GetData() *DescribeTopKeysResponseBodyData {
	return s.Data
}

func (s *DescribeTopKeysResponseBody) GetMessage() *string {
	return s.Message
}

func (s *DescribeTopKeysResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeTopKeysResponseBody) GetSuccess() *string {
	return s.Success
}

func (s *DescribeTopKeysResponseBody) SetCode(v string) *DescribeTopKeysResponseBody {
	s.Code = &v
	return s
}

func (s *DescribeTopKeysResponseBody) SetData(v *DescribeTopKeysResponseBodyData) *DescribeTopKeysResponseBody {
	s.Data = v
	return s
}

func (s *DescribeTopKeysResponseBody) SetMessage(v string) *DescribeTopKeysResponseBody {
	s.Message = &v
	return s
}

func (s *DescribeTopKeysResponseBody) SetRequestId(v string) *DescribeTopKeysResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeTopKeysResponseBody) SetSuccess(v string) *DescribeTopKeysResponseBody {
	s.Success = &v
	return s
}

func (s *DescribeTopKeysResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type DescribeTopKeysResponseBodyData struct {
	List []*DescribeTopKeysResponseBodyDataList `json:"List,omitempty" xml:"List,omitempty" type:"Repeated"`
	// example:
	//
	// 1
	PageNo *int32 `json:"PageNo,omitempty" xml:"PageNo,omitempty"`
	// example:
	//
	// 10
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// example:
	//
	// 128
	Total *int32 `json:"Total,omitempty" xml:"Total,omitempty"`
}

func (s DescribeTopKeysResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s DescribeTopKeysResponseBodyData) GoString() string {
	return s.String()
}

func (s *DescribeTopKeysResponseBodyData) GetList() []*DescribeTopKeysResponseBodyDataList {
	return s.List
}

func (s *DescribeTopKeysResponseBodyData) GetPageNo() *int32 {
	return s.PageNo
}

func (s *DescribeTopKeysResponseBodyData) GetPageSize() *int32 {
	return s.PageSize
}

func (s *DescribeTopKeysResponseBodyData) GetTotal() *int32 {
	return s.Total
}

func (s *DescribeTopKeysResponseBodyData) SetList(v []*DescribeTopKeysResponseBodyDataList) *DescribeTopKeysResponseBodyData {
	s.List = v
	return s
}

func (s *DescribeTopKeysResponseBodyData) SetPageNo(v int32) *DescribeTopKeysResponseBodyData {
	s.PageNo = &v
	return s
}

func (s *DescribeTopKeysResponseBodyData) SetPageSize(v int32) *DescribeTopKeysResponseBodyData {
	s.PageSize = &v
	return s
}

func (s *DescribeTopKeysResponseBodyData) SetTotal(v int32) *DescribeTopKeysResponseBodyData {
	s.Total = &v
	return s
}

func (s *DescribeTopKeysResponseBodyData) Validate() error {
	if s.List != nil {
		for _, item := range s.List {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeTopKeysResponseBodyDataList struct {
	// example:
	//
	// 4
	BlocksRead *int64 `json:"BlocksRead,omitempty" xml:"BlocksRead,omitempty"`
	// example:
	//
	// 192.0.2.10:52341
	ClientAddress *string `json:"ClientAddress,omitempty" xml:"ClientAddress,omitempty"`
	// example:
	//
	// 2.7.0
	ClientVersion *string `json:"ClientVersion,omitempty" xml:"ClientVersion,omitempty"`
	// example:
	//
	// 2026-12-06T10:13:20Z
	ExecuteTime *string `json:"ExecuteTime,omitempty" xml:"ExecuteTime,omitempty"`
	// example:
	//
	// Get
	Method *string `json:"Method,omitempty" xml:"Method,omitempty"`
	// example:
	//
	// GET
	Operation *string `json:"Operation,omitempty" xml:"Operation,omitempty"`
	// example:
	//
	// 1796552000000
	OriginTime *int64 `json:"OriginTime,omitempty" xml:"OriginTime,omitempty"`
	// example:
	//
	// userId,1001
	PrimaryKeys *string `json:"PrimaryKeys,omitempty" xml:"PrimaryKeys,omitempty"`
	// example:
	//
	// 12.5
	Qps *float64 `json:"Qps,omitempty" xml:"Qps,omitempty"`
	// example:
	//
	// Get {"row":"user:1001"}
	Request *string `json:"Request,omitempty" xml:"Request,omitempty"`
	// example:
	//
	// user:1001
	RowKey *string `json:"RowKey,omitempty" xml:"RowKey,omitempty"`
	// example:
	//
	// 3.2
	Rt *float64 `json:"Rt,omitempty" xml:"Rt,omitempty"`
	// example:
	//
	// default.users
	TableName *string `json:"TableName,omitempty" xml:"TableName,omitempty"`
	// example:
	//
	// 64.0
	Throughput *float64 `json:"Throughput,omitempty" xml:"Throughput,omitempty"`
}

func (s DescribeTopKeysResponseBodyDataList) String() string {
	return dara.Prettify(s)
}

func (s DescribeTopKeysResponseBodyDataList) GoString() string {
	return s.String()
}

func (s *DescribeTopKeysResponseBodyDataList) GetBlocksRead() *int64 {
	return s.BlocksRead
}

func (s *DescribeTopKeysResponseBodyDataList) GetClientAddress() *string {
	return s.ClientAddress
}

func (s *DescribeTopKeysResponseBodyDataList) GetClientVersion() *string {
	return s.ClientVersion
}

func (s *DescribeTopKeysResponseBodyDataList) GetExecuteTime() *string {
	return s.ExecuteTime
}

func (s *DescribeTopKeysResponseBodyDataList) GetMethod() *string {
	return s.Method
}

func (s *DescribeTopKeysResponseBodyDataList) GetOperation() *string {
	return s.Operation
}

func (s *DescribeTopKeysResponseBodyDataList) GetOriginTime() *int64 {
	return s.OriginTime
}

func (s *DescribeTopKeysResponseBodyDataList) GetPrimaryKeys() *string {
	return s.PrimaryKeys
}

func (s *DescribeTopKeysResponseBodyDataList) GetQps() *float64 {
	return s.Qps
}

func (s *DescribeTopKeysResponseBodyDataList) GetRequest() *string {
	return s.Request
}

func (s *DescribeTopKeysResponseBodyDataList) GetRowKey() *string {
	return s.RowKey
}

func (s *DescribeTopKeysResponseBodyDataList) GetRt() *float64 {
	return s.Rt
}

func (s *DescribeTopKeysResponseBodyDataList) GetTableName() *string {
	return s.TableName
}

func (s *DescribeTopKeysResponseBodyDataList) GetThroughput() *float64 {
	return s.Throughput
}

func (s *DescribeTopKeysResponseBodyDataList) SetBlocksRead(v int64) *DescribeTopKeysResponseBodyDataList {
	s.BlocksRead = &v
	return s
}

func (s *DescribeTopKeysResponseBodyDataList) SetClientAddress(v string) *DescribeTopKeysResponseBodyDataList {
	s.ClientAddress = &v
	return s
}

func (s *DescribeTopKeysResponseBodyDataList) SetClientVersion(v string) *DescribeTopKeysResponseBodyDataList {
	s.ClientVersion = &v
	return s
}

func (s *DescribeTopKeysResponseBodyDataList) SetExecuteTime(v string) *DescribeTopKeysResponseBodyDataList {
	s.ExecuteTime = &v
	return s
}

func (s *DescribeTopKeysResponseBodyDataList) SetMethod(v string) *DescribeTopKeysResponseBodyDataList {
	s.Method = &v
	return s
}

func (s *DescribeTopKeysResponseBodyDataList) SetOperation(v string) *DescribeTopKeysResponseBodyDataList {
	s.Operation = &v
	return s
}

func (s *DescribeTopKeysResponseBodyDataList) SetOriginTime(v int64) *DescribeTopKeysResponseBodyDataList {
	s.OriginTime = &v
	return s
}

func (s *DescribeTopKeysResponseBodyDataList) SetPrimaryKeys(v string) *DescribeTopKeysResponseBodyDataList {
	s.PrimaryKeys = &v
	return s
}

func (s *DescribeTopKeysResponseBodyDataList) SetQps(v float64) *DescribeTopKeysResponseBodyDataList {
	s.Qps = &v
	return s
}

func (s *DescribeTopKeysResponseBodyDataList) SetRequest(v string) *DescribeTopKeysResponseBodyDataList {
	s.Request = &v
	return s
}

func (s *DescribeTopKeysResponseBodyDataList) SetRowKey(v string) *DescribeTopKeysResponseBodyDataList {
	s.RowKey = &v
	return s
}

func (s *DescribeTopKeysResponseBodyDataList) SetRt(v float64) *DescribeTopKeysResponseBodyDataList {
	s.Rt = &v
	return s
}

func (s *DescribeTopKeysResponseBodyDataList) SetTableName(v string) *DescribeTopKeysResponseBodyDataList {
	s.TableName = &v
	return s
}

func (s *DescribeTopKeysResponseBodyDataList) SetThroughput(v float64) *DescribeTopKeysResponseBodyDataList {
	s.Throughput = &v
	return s
}

func (s *DescribeTopKeysResponseBodyDataList) Validate() error {
	return dara.Validate(s)
}
