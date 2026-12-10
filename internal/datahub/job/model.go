package job

import (
	"front-office/pkg/common/model"
	"time"
)

type logTransProductCatalog struct {
	MemberID               uint             `json:"member_id"`
	CompanyID              uint             `json:"company_id"`
	JobID                  uint             `json:"job_id"`
	ProductID              uint             `json:"product_id"`
	LoanNo                 string           `json:"loan_no"`
	Status                 string           `json:"status"`
	Message                *string          `json:"message"`
	Input                  *logTransInput   `json:"input"`
	RawData                any              `json:"data"`
	Data                   logTransDataBase `json:"-"`
	PricingStrategy        string           `json:"pricing_strategy"`
	TransactionId          string           `json:"transaction_id"`
	DateTime               string           `json:"datetime"`
	RefTransProductCatalog any              `json:"ref_trans_product_catalog"`
}

type refTransProductCatalog struct {
	Data struct {
		NPWP string `json:"npwp"`
	}
	Input struct {
		Name        string `json:"name"`
		NIK         string `json:"nik"`
		PhoneNumber string `json:"phone_number"`
		NPWP        string `json:"npwp"`
		NPWPOrNIK   string `json:"npwp_or_nik"`
	} `json:"input"`
}

type logTransData struct {
	Remarks          *string                 `json:"remarks,omitempty"`
	Status           *string                 `json:"status,omitempty"`
	QueryCount       *int                    `json:"query_count,omitempty"`
	Nama             *string                 `json:"nama,omitempty"`
	Score            *string                 `json:"score,omitempty"`
	Alamat           *string                 `json:"alamat,omitempty"`
	NPWP             *string                 `json:"npwp,omitempty"`
	NPWPVerification *string                 `json:"npwp_verification,omitempty"`
	TaxCompliance    *string                 `json:"tax_compliance,omitempty"`
	Result           []dataNegativeRecordAPI `json:"result,omitempty"`
}

type logTransInput struct {
	Name        *string `json:"name,omitempty"`
	NIK         *string `json:"nik,omitempty"`
	PhoneNumber *string `json:"phone_number,omitempty"`
	NPWP        *string `json:"npwp,omitempty"`
	NPWPOrNIK   *string `json:"npwp_or_nik,omitempty"`
	LoanNo      string  `json:"loan_no,omitempty"`
	LoanId      string  `json:"loan_id,omitempty"`
	CompanyName *string `json:"company_name,omitempty"`
}

type logTransDataNegativeRecord struct {
	logTransData
	Result []dataNegativeRecordAPI `json:"result"`
}

type jobListResponse struct {
	Jobs      []job `json:"jobs"`
	TotalData int64 `json:"total_data"`
}

type job struct {
	JobId        uint   `json:"job_id"`
	ProductId    uint   `json:"product_id"`
	MemberId     uint   `json:"member_id"`
	CompanyId    uint   `json:"company_id"`
	Total        int    `json:"total"`
	SuccessCount int    `json:"success_count"`
	Status       string `json:"status"`
	StartTime    string `json:"start_time"`
	EndTime      string `json:"end_time"`
}

type jobListClientResponse struct {
	Jobs      []jobClient `json:"jobs"`
	TotalData int64       `json:"total_data"`
}

type jobClient struct {
	Id           uint   `json:"id"`
	ProductId    uint   `json:"product_id"`
	MemberId     uint   `json:"member_id"`
	CompanyId    uint   `json:"company_id"`
	Total        int    `json:"total"`
	SuccessCount int    `json:"success_count"`
	Status       string `json:"status"`
	StartTime    string `json:"start_time"`
	EndTime      string `json:"end_time"`
}

type jobGenRetailData struct {
	Logs      []jobsScoreezy `json:"logs"`
	TotalData int64          `json:"total_data"`
}

type dataNegativeRecordAPI struct {
	CompanyName         string `json:"company_name"`
	CaseStatus          string `json:"case_status"`
	Court               string `json:"court"`
	CaseNumber          string `json:"case_number"`
	CaseCodeDescription string `json:"case_code_description"`
	PartyStatus         string `json:"party_status"`
	CaseClassification  string `json:"case_classification"`
	RegistrationDate    string `json:"registration_date"`
	CaseDuration        string `json:"case_duration"`
	SimilarityScore     string `json:"similarity_score"`
}

type jobsScoreezy struct {
	Id          uint   `json:"id"`
	MemberId    uint   `json:"member_id"`
	CompanyId   uint   `json:"company_id"`
	ProductId   uint   `json:"product_id"`
	HitType     string `json:"hit_type"`
	ProductType string `json:"product_type"`
	Total       int    `json:"total"`
	CreatedAt   string `json:"created_at"`
}

type jobDetailResponse struct {
	TotalData                  int64                     `json:"total_data"`
	TotalDataPercentageSuccess int64                     `json:"total_data_percentage_success"`
	TotalDataPercentageFail    int64                     `json:"total_data_percentage_fail"`
	TotalDataPercentageError   int64                     `json:"total_data_percentage_error"`
	JobDetails                 []*logTransProductCatalog `json:"job_details"`
}

type CreateJobRequest struct {
	ProductId uint   `json:"product_id" validate:"required~Field product id is required"`
	MemberId  string `json:"member_id" validate:"required~Field member id is required"`
	CompanyId string `json:"company_id" validate:"required~Field company id is required"`
	Total     int    `json:"total" validate:"required~Field total is required"`
}

type UpdateJobRequest struct {
	SuccessCount *uint      `json:"success_count"`
	Status       *string    `json:"status"`
	EndAt        *time.Time `json:"end_at"`
}

type createJobRespData struct {
	JobId     uint `json:"job_id"`
	MemberId  uint `json:"member_id"`
	CompanyId uint `json:"company_id"`
}

type logFilter struct {
	Page        string
	Size        string
	Offset      string
	StartDate   string
	EndDate     string
	JobId       string
	ProductSlug string
	AuthCtx     *model.AuthContext
	IsMasked    bool
	Keyword     string
}
