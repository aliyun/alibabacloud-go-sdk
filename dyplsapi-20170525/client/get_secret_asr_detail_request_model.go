// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetSecretAsrDetailRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCallId(v string) *GetSecretAsrDetailRequest
	GetCallId() *string
	SetCallTime(v string) *GetSecretAsrDetailRequest
	GetCallTime() *string
	SetPoolKey(v string) *GetSecretAsrDetailRequest
	GetPoolKey() *string
}

type GetSecretAsrDetailRequest struct {
	// The ID of the call record, which is used to identify a call record.
	//
	// You can obtain the ID by using one of the following methods:
	//
	// - Go to the [Call Record Query](https://dyplsnext.console.aliyun.com/call) page in the console to query and obtain the **call record ID**.
	//
	// - View the **call_id*	- field in the **recording status report*	- receipt message.
	//
	// This parameter is required.
	//
	// example:
	//
	// 225625****
	CallId *string `json:"CallId,omitempty" xml:"CallId,omitempty"`
	// The time when the call was initiated in the call record.
	//
	// You can obtain the time by using one of the following methods:
	//
	// - Go to the [Call Record Query](https://dyplsnext.console.aliyun.com/call) page in the console to query and obtain the **call initiation*	- time in the **Call Time*	- column.
	//
	// - View the **call_time*	- field in the **recording status report*	- receipt message.
	//
	// > The **CallTime*	- parameter does not support timestamps.
	//
	// This parameter is required.
	//
	// example:
	//
	// 2019-03-05 12:00:00
	CallTime *string `json:"CallTime,omitempty" xml:"CallTime,omitempty"`
	// The key of the number pool.
	//
	// You can obtain the key on the [Number Pool Management](https://dyplsnext.console.aliyun.com/number-pool) page in the Phone Number Privacy Protection console.
	//
	// This parameter is required.
	//
	// example:
	//
	// FC2267****
	PoolKey *string `json:"PoolKey,omitempty" xml:"PoolKey,omitempty"`
}

func (s GetSecretAsrDetailRequest) String() string {
	return dara.Prettify(s)
}

func (s GetSecretAsrDetailRequest) GoString() string {
	return s.String()
}

func (s *GetSecretAsrDetailRequest) GetCallId() *string {
	return s.CallId
}

func (s *GetSecretAsrDetailRequest) GetCallTime() *string {
	return s.CallTime
}

func (s *GetSecretAsrDetailRequest) GetPoolKey() *string {
	return s.PoolKey
}

func (s *GetSecretAsrDetailRequest) SetCallId(v string) *GetSecretAsrDetailRequest {
	s.CallId = &v
	return s
}

func (s *GetSecretAsrDetailRequest) SetCallTime(v string) *GetSecretAsrDetailRequest {
	s.CallTime = &v
	return s
}

func (s *GetSecretAsrDetailRequest) SetPoolKey(v string) *GetSecretAsrDetailRequest {
	s.PoolKey = &v
	return s
}

func (s *GetSecretAsrDetailRequest) Validate() error {
	return dara.Validate(s)
}
