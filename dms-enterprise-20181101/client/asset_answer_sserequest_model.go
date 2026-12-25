// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAssetAnswerSSERequest interface {
	dara.Model
	String() string
	GoString() string
	SetDbId(v string) *AssetAnswerSSERequest
	GetDbId() *string
	SetModel(v string) *AssetAnswerSSERequest
	GetModel() *string
	SetQuery(v string) *AssetAnswerSSERequest
	GetQuery() *string
	SetQueryId(v string) *AssetAnswerSSERequest
	GetQueryId() *string
	SetSessionId(v string) *AssetAnswerSSERequest
	GetSessionId() *string
}

type AssetAnswerSSERequest struct {
	// The database ID. This parameter is optional. If you specify this parameter, the Q&A is performed within the specified database. If you do not specify this parameter, tenant-level cross-database global Q&A is performed. You can call the [ListDatabases](https://help.aliyun.com/document_detail/141873.html) operation to obtain the database ID.
	//
	// example:
	//
	// 78459741
	DbId *string `json:"DbId,omitempty" xml:"DbId,omitempty"`
	// The name of the selected model. Only Qwen series models are supported.
	//
	// example:
	//
	// qwen-max
	Model *string `json:"Model,omitempty" xml:"Model,omitempty"`
	// The natural language question from the user.
	//
	// This parameter is required.
	//
	// example:
	//
	// Find the user table
	Query *string `json:"Query,omitempty" xml:"Query,omitempty"`
	// The request ID for the current Q&A round. This ID is used in the requestId field of SSE events.
	//
	// example:
	//
	// test_001
	QueryId *string `json:"QueryId,omitempty" xml:"QueryId,omitempty"`
	// The session ID. This ID is used to associate the context of multi-turn conversations.
	//
	// example:
	//
	// 48363552-225c-4c93-aeab-ea9b9d064b96
	SessionId *string `json:"SessionId,omitempty" xml:"SessionId,omitempty"`
}

func (s AssetAnswerSSERequest) String() string {
	return dara.Prettify(s)
}

func (s AssetAnswerSSERequest) GoString() string {
	return s.String()
}

func (s *AssetAnswerSSERequest) GetDbId() *string {
	return s.DbId
}

func (s *AssetAnswerSSERequest) GetModel() *string {
	return s.Model
}

func (s *AssetAnswerSSERequest) GetQuery() *string {
	return s.Query
}

func (s *AssetAnswerSSERequest) GetQueryId() *string {
	return s.QueryId
}

func (s *AssetAnswerSSERequest) GetSessionId() *string {
	return s.SessionId
}

func (s *AssetAnswerSSERequest) SetDbId(v string) *AssetAnswerSSERequest {
	s.DbId = &v
	return s
}

func (s *AssetAnswerSSERequest) SetModel(v string) *AssetAnswerSSERequest {
	s.Model = &v
	return s
}

func (s *AssetAnswerSSERequest) SetQuery(v string) *AssetAnswerSSERequest {
	s.Query = &v
	return s
}

func (s *AssetAnswerSSERequest) SetQueryId(v string) *AssetAnswerSSERequest {
	s.QueryId = &v
	return s
}

func (s *AssetAnswerSSERequest) SetSessionId(v string) *AssetAnswerSSERequest {
	s.SessionId = &v
	return s
}

func (s *AssetAnswerSSERequest) Validate() error {
	return dara.Validate(s)
}
