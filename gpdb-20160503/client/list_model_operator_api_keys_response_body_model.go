// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListModelOperatorApiKeysResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetApiKeys(v []*ListModelOperatorApiKeysResponseBodyApiKeys) *ListModelOperatorApiKeysResponseBody
	GetApiKeys() []*ListModelOperatorApiKeysResponseBodyApiKeys
	SetPageNumber(v int32) *ListModelOperatorApiKeysResponseBody
	GetPageNumber() *int32
	SetPageRecordCount(v int32) *ListModelOperatorApiKeysResponseBody
	GetPageRecordCount() *int32
	SetRequestId(v string) *ListModelOperatorApiKeysResponseBody
	GetRequestId() *string
	SetTotalRecordCount(v int32) *ListModelOperatorApiKeysResponseBody
	GetTotalRecordCount() *int32
}

type ListModelOperatorApiKeysResponseBody struct {
	// The list of API keys for which no deletion request has been initiated. After a deletion request is accepted, the key no longer appears in this list.
	ApiKeys []*ListModelOperatorApiKeysResponseBodyApiKeys `json:"ApiKeys,omitempty" xml:"ApiKeys,omitempty" type:"Repeated"`
	// The current page number.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The number of entries on the current page.
	//
	// example:
	//
	// 1
	PageRecordCount *int32 `json:"PageRecordCount,omitempty" xml:"PageRecordCount,omitempty"`
	// The request ID.
	//
	// example:
	//
	// ABB39CC3-4488-4857-905D-2E4A051D0521
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The total number of entries.
	//
	// example:
	//
	// 2
	TotalRecordCount *int32 `json:"TotalRecordCount,omitempty" xml:"TotalRecordCount,omitempty"`
}

func (s ListModelOperatorApiKeysResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListModelOperatorApiKeysResponseBody) GoString() string {
	return s.String()
}

func (s *ListModelOperatorApiKeysResponseBody) GetApiKeys() []*ListModelOperatorApiKeysResponseBodyApiKeys {
	return s.ApiKeys
}

func (s *ListModelOperatorApiKeysResponseBody) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *ListModelOperatorApiKeysResponseBody) GetPageRecordCount() *int32 {
	return s.PageRecordCount
}

func (s *ListModelOperatorApiKeysResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListModelOperatorApiKeysResponseBody) GetTotalRecordCount() *int32 {
	return s.TotalRecordCount
}

func (s *ListModelOperatorApiKeysResponseBody) SetApiKeys(v []*ListModelOperatorApiKeysResponseBodyApiKeys) *ListModelOperatorApiKeysResponseBody {
	s.ApiKeys = v
	return s
}

func (s *ListModelOperatorApiKeysResponseBody) SetPageNumber(v int32) *ListModelOperatorApiKeysResponseBody {
	s.PageNumber = &v
	return s
}

func (s *ListModelOperatorApiKeysResponseBody) SetPageRecordCount(v int32) *ListModelOperatorApiKeysResponseBody {
	s.PageRecordCount = &v
	return s
}

func (s *ListModelOperatorApiKeysResponseBody) SetRequestId(v string) *ListModelOperatorApiKeysResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListModelOperatorApiKeysResponseBody) SetTotalRecordCount(v int32) *ListModelOperatorApiKeysResponseBody {
	s.TotalRecordCount = &v
	return s
}

func (s *ListModelOperatorApiKeysResponseBody) Validate() error {
	if s.ApiKeys != nil {
		for _, item := range s.ApiKeys {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListModelOperatorApiKeysResponseBodyApiKeys struct {
	// The API key ID.
	//
	// example:
	//
	// 1
	ApiKeyId *int32 `json:"ApiKeyId,omitempty" xml:"ApiKeyId,omitempty"`
	// The creation time.
	//
	// example:
	//
	// 2026-06-01T00:00:00Z
	CreateTime *string `json:"CreateTime,omitempty" xml:"CreateTime,omitempty"`
	// The description.
	//
	// example:
	//
	// test-apikey
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The complete HTTP(S) endpoint for calling the model operator service. This field is returned only when Status is Running. This field is not returned for other statuses. The list operation does not return the plaintext API key. To obtain the plaintext API key, call DescribeModelOperatorApiKey.
	//
	// example:
	//
	// https://xxxx
	Endpoint *string `json:"Endpoint,omitempty" xml:"Endpoint,omitempty"`
	// The status of the API key. The statuses returned in the list include:
	//
	// - Creating: The API key is being created.
	//
	// - Running: The API key is running.
	//
	// - Locked: The API key is locked and cannot be used to call the model operator service. This status may also be displayed when the API key is being locked or unlocked.
	//
	// API keys for which a deletion request has been accepted no longer appear in the list. You can call DescribeModelOperatorApiKey to query the Deleting status. After the cleanup is complete, a detail query returns a resource not found error. The status indicates the processing result on the control plane. A short propagation delay may occur before the status takes effect on the data plane.
	//
	// example:
	//
	// Running
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
}

func (s ListModelOperatorApiKeysResponseBodyApiKeys) String() string {
	return dara.Prettify(s)
}

func (s ListModelOperatorApiKeysResponseBodyApiKeys) GoString() string {
	return s.String()
}

func (s *ListModelOperatorApiKeysResponseBodyApiKeys) GetApiKeyId() *int32 {
	return s.ApiKeyId
}

func (s *ListModelOperatorApiKeysResponseBodyApiKeys) GetCreateTime() *string {
	return s.CreateTime
}

func (s *ListModelOperatorApiKeysResponseBodyApiKeys) GetDescription() *string {
	return s.Description
}

func (s *ListModelOperatorApiKeysResponseBodyApiKeys) GetEndpoint() *string {
	return s.Endpoint
}

func (s *ListModelOperatorApiKeysResponseBodyApiKeys) GetStatus() *string {
	return s.Status
}

func (s *ListModelOperatorApiKeysResponseBodyApiKeys) SetApiKeyId(v int32) *ListModelOperatorApiKeysResponseBodyApiKeys {
	s.ApiKeyId = &v
	return s
}

func (s *ListModelOperatorApiKeysResponseBodyApiKeys) SetCreateTime(v string) *ListModelOperatorApiKeysResponseBodyApiKeys {
	s.CreateTime = &v
	return s
}

func (s *ListModelOperatorApiKeysResponseBodyApiKeys) SetDescription(v string) *ListModelOperatorApiKeysResponseBodyApiKeys {
	s.Description = &v
	return s
}

func (s *ListModelOperatorApiKeysResponseBodyApiKeys) SetEndpoint(v string) *ListModelOperatorApiKeysResponseBodyApiKeys {
	s.Endpoint = &v
	return s
}

func (s *ListModelOperatorApiKeysResponseBodyApiKeys) SetStatus(v string) *ListModelOperatorApiKeysResponseBodyApiKeys {
	s.Status = &v
	return s
}

func (s *ListModelOperatorApiKeysResponseBodyApiKeys) Validate() error {
	return dara.Validate(s)
}
