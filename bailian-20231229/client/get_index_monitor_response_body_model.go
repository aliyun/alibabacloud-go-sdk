// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetIndexMonitorResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *GetIndexMonitorResponseBody
	GetCode() *string
	SetData(v interface{}) *GetIndexMonitorResponseBody
	GetData() interface{}
	SetMessage(v string) *GetIndexMonitorResponseBody
	GetMessage() *string
	SetRequestId(v string) *GetIndexMonitorResponseBody
	GetRequestId() *string
	SetStatus(v int32) *GetIndexMonitorResponseBody
	GetStatus() *int32
	SetSuccess(v bool) *GetIndexMonitorResponseBody
	GetSuccess() *bool
}

type GetIndexMonitorResponseBody struct {
	// The status code.
	//
	// example:
	//
	// 200
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The core data object of the response.
	//
	// **pipelineCommercialType*	- (String): The knowledge base edition.
	//
	// - standard: Standard Edition.
	//
	// - enterprise: Ultimate Edition.
	//
	// **storageMonitorData*	- (Object): The storage monitoring data of the knowledge base.
	//
	// - indexStorageLimit (Number): The index storage quota of the knowledge base, in GB.
	//
	// - indexStorageUsage (Number): The current index storage usage of the knowledge base, in GB.
	//
	// **pipelineCommercialCu*	- (Integer): The RCU of the Ultimate Edition knowledge base, such as 2.
	//
	// **qpsMonitorData*	- (Object): The retrieve (QPS) aggregation monitoring data of the knowledge base over the entire query period.
	//
	// - peakQps (Integer): The peak QPS over the entire period.
	//
	// - totalRequests (Integer): The total number of requests over the entire period.
	//
	// - avgQpsOfActiveSeconds (Number): The average QPS of all active seconds (seconds with invoke operations) over the entire period.
	//
	// - monitorData (Array): The detailed monitoring data array divided by time windows. Each object in the array represents the statistics information of a time window.
	//
	//
	//     <details>
	//
	//     <summary>Sub property</summary>
	//
	//
	//
	//     - successData (Object): The statistics information of successful requests within the window.
	//
	//     - limitData (Object): The statistics information of throttled requests within the window.
	//
	//     - failData (Object): The statistics information of failed invoke operations within the window.
	//
	//     - peakQpsInWindowRange (Integer): The total peak QPS (successful + throttled + failed) within the window.
	//
	//     - totalRequests (Integer): The total number of requests (successful + throttled + failed) within the window.
	//
	//     - windowRange (Integer): The start time of the time window (UNIX timestamp in seconds).
	//
	//     - windowRangeEnd (Integer): The end time of the time window (UNIX timestamp in seconds).
	//
	//     - avgQpsOfActiveSeconds (Number): The average QPS of active seconds within the window.
	//
	//     **The internal structures of successData, limitData, and failData are identical, as follows:**
	//
	//     - peakQpsInWindowRange (Integer): The peak QPS for the corresponding status.
	//
	//     - totalRequests (Integer): The total number of requests for the corresponding status.
	//
	//     - avgQpsOfActiveSeconds (Number): The average QPS of active seconds for the corresponding status.
	//
	//     </details>
	//
	// example:
	//
	// {
	//
	//     "code": "Success",
	//
	//     "status_code": 200,
	//
	//     "data": {
	//
	// "pipelineCommercialType": "standard",       "storageMonitorData": Object{...},
	//
	//         "qpsMonitorData": Object{...}
	//
	//     },
	//
	//     "success": true,
	//
	//     "message": "success",
	//
	//     "request_id": "65d34b79-b97e-478e-a0a3-xxx",
	//
	//     "status": "SUCCESS"
	//
	// }
	Data interface{} `json:"Data,omitempty" xml:"Data,omitempty"`
	// The status message.
	//
	// example:
	//
	// success
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 778C0B3B-xxxx-5FC1-A947-36EDD13606AB
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The status code returned by the operation.
	//
	// example:
	//
	// SUCCESS
	Status *int32 `json:"Status,omitempty" xml:"Status,omitempty"`
	// Indicates whether the request is successful.
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s GetIndexMonitorResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetIndexMonitorResponseBody) GoString() string {
	return s.String()
}

func (s *GetIndexMonitorResponseBody) GetCode() *string {
	return s.Code
}

func (s *GetIndexMonitorResponseBody) GetData() interface{} {
	return s.Data
}

func (s *GetIndexMonitorResponseBody) GetMessage() *string {
	return s.Message
}

func (s *GetIndexMonitorResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetIndexMonitorResponseBody) GetStatus() *int32 {
	return s.Status
}

func (s *GetIndexMonitorResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *GetIndexMonitorResponseBody) SetCode(v string) *GetIndexMonitorResponseBody {
	s.Code = &v
	return s
}

func (s *GetIndexMonitorResponseBody) SetData(v interface{}) *GetIndexMonitorResponseBody {
	s.Data = v
	return s
}

func (s *GetIndexMonitorResponseBody) SetMessage(v string) *GetIndexMonitorResponseBody {
	s.Message = &v
	return s
}

func (s *GetIndexMonitorResponseBody) SetRequestId(v string) *GetIndexMonitorResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetIndexMonitorResponseBody) SetStatus(v int32) *GetIndexMonitorResponseBody {
	s.Status = &v
	return s
}

func (s *GetIndexMonitorResponseBody) SetSuccess(v bool) *GetIndexMonitorResponseBody {
	s.Success = &v
	return s
}

func (s *GetIndexMonitorResponseBody) Validate() error {
	return dara.Validate(s)
}
