// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iQuerySmarttagJobRequest interface {
	dara.Model
	String() string
	GoString() string
	SetJobId(v string) *QuerySmarttagJobRequest
	GetJobId() *string
	SetParams(v string) *QuerySmarttagJobRequest
	GetParams() *string
}

type QuerySmarttagJobRequest struct {
	// The ID of the smart tag job to query. You can obtain the ID from the response parameters of the [SubmitSmarttagJob](https://help.aliyun.com/document_detail/478786.html) operation.
	//
	// This parameter is required.
	//
	// example:
	//
	// 88c6ca184c0e47098a5b665e2****
	JobId *string `json:"JobId,omitempty" xml:"JobId,omitempty"`
	// The additional request parameters, represented as a JSON string. Example: {"labelResultType":"auto"}. The labelResultType parameter is of the String type. Valid values:
	//
	// - auto: machine tagging results.
	//
	// - hmi: human-machine collaboration results.
	//
	// example:
	//
	// {"labelResultType":"auto"}
	Params *string `json:"Params,omitempty" xml:"Params,omitempty"`
}

func (s QuerySmarttagJobRequest) String() string {
	return dara.Prettify(s)
}

func (s QuerySmarttagJobRequest) GoString() string {
	return s.String()
}

func (s *QuerySmarttagJobRequest) GetJobId() *string {
	return s.JobId
}

func (s *QuerySmarttagJobRequest) GetParams() *string {
	return s.Params
}

func (s *QuerySmarttagJobRequest) SetJobId(v string) *QuerySmarttagJobRequest {
	s.JobId = &v
	return s
}

func (s *QuerySmarttagJobRequest) SetParams(v string) *QuerySmarttagJobRequest {
	s.Params = &v
	return s
}

func (s *QuerySmarttagJobRequest) Validate() error {
	return dara.Validate(s)
}
