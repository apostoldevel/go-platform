package verification

import (
	"github.com/apostoldevel/go-platform/lib/openapi"
)

// Row is one verification code of the caller.
type Row struct {
	ID            string  `json:"id" format:"uuid" doc:"Identifier of the code."`
	Type          string  `json:"type" enum:"email,phone" doc:"Channel of the code."`
	Code          string  `json:"code" doc:"The code."`
	Used          *string `json:"used" format:"date-time" doc:"Time the code was spent or replaced, or null."`
	ValidFromDate string  `json:"validfromdate" format:"date-time" doc:"Start of the validity of the code."`
	ValidToDate   string  `json:"validtodate" format:"date-time" doc:"End of the validity of the code."`
}

// Input is the body of POST /verification/codes.
type Input struct {
	Type string  `json:"type" required:"create" enum:"email,phone" doc:"Channel of the code."`
	Code *string `json:"code" doc:"The value of the code, not empty; generated when absent: a UUID for email, six digits for phone. POST /api/v2/verification/codes/confirm accepts only a UUID, so an e-mail code that is not a UUID cannot be confirmed there."`
}

// ConfirmInput is the body of POST /verification/codes/confirm.
type ConfirmInput struct {
	Type string  `json:"type" enum:"email" doc:"Optional; only an e-mail code is confirmed here."`
	Code *string `json:"code" required:"create" format:"uuid" doc:"The code from the letter."`
}

// Confirmed is the answer of a confirmation.
type Confirmed struct {
	Confirmed bool `json:"confirmed" doc:"Always true: a code that is not accepted is answered with 400."`
}

// Operations is the module's description of its routes.
func (m *module) Operations() []openapi.Operation { return openapi.Docs(m.docs()...) }

var _ openapi.Documented = (*module)(nil)

// listParams are openapi.ListParams with `fields` said as this list treats it.
func listParams() []openapi.Param {
	ps := openapi.ListParams()
	for i := range ps {
		if ps[i].Name == "fields" {
			ps[i].Description = "Comma-separated properties to return; the others are left out of each item. A name the row does not have is ignored."
		}
	}
	return ps
}

func (m *module) docs() []openapi.Doc {
	p := codes.Prefix
	row := openapi.Schema{Name: "VerificationCode", Value: Row{}, Mode: openapi.Row,
		Description: "A verification code of the caller. Every property is present, a property that has no value is null. In a list answered with `fields`, only the named properties are present."}
	in := openapi.Schema{Name: "VerificationCodeInput", Value: Input{}, Mode: openapi.Create,
		Description: "Body of POST " + p + ". A key the schema does not name is refused with 400."}
	confirm := openapi.Schema{Name: "VerificationCodeConfirm", Value: ConfirmInput{}, Mode: openapi.Create,
		Description: "Body of POST " + p + "/confirm. A key the schema does not name is refused with 400."}
	etag := openapi.Header{Name: "ETag", Description: "Weak ETag of the row: a digest of it.", Schema: openapi.String}
	tooLarge := openapi.Response{Status: "413", Problem: true, Description: "The body is over 1 MiB."}
	const admin = " Administrators only."
	return []openapi.Doc{
		{Method: "GET", Path: p, ID: "verification_codes_list", Tag: "verification", Administrative: true,
			Summary:     "List the caller's verification codes",
			Description: "The verification codes of the caller's own account, filtered, sorted and paged. total counts the rows of the same selection before paging." + admin,
			Params:      listParams(),
			OK:          openapi.OK200("The page.", openapi.Page(row)),
			Bad:         "A bad filter, sort, fields or page value, or a query parameter the list does not know."},
		{Method: "GET", Path: p + "/{id}", ID: "verification_code_get", Tag: "verification", Administrative: true,
			Summary:     "Get a verification code",
			Description: "One verification code of the caller's own account. The answer carries an ETag and honours If-None-Match." + admin,
			Params: []openapi.Param{openapi.PathID("id", "Identifier of the code."), {Name: "If-None-Match", In: "header", Schema: openapi.String,
				Description: "The ETag of the copy the client holds: when it is current the answer is 304 with no body."}},
			OK:       []openapi.Response{{Status: "200", Description: "The code.", Schema: row, Headers: []openapi.Header{etag}}},
			Bad:      "The id is not a UUID.",
			NotFound: "The caller has no such code.",
			Extra:    []openapi.Response{{Status: "304", Description: "The code has not changed since If-None-Match. No body.", Headers: []openapi.Header{etag}}}},
		{Method: "POST", Path: p, ID: "verification_code_create", Tag: "verification", Administrative: true,
			Summary:     "Issue a verification code",
			Description: "A new code for the caller's own account; an earlier code of the same channel that is still valid stops being valid. An e-mail code is valid for one day, a phone code for five minutes." + admin,
			Params: []openapi.Param{{Name: "Idempotency-Key", In: "header", Schema: openapi.String,
				Description: openapi.IdempotencyKeyDescription}},
			Body: &openapi.Body{Required: true, Schema: in},
			OK: []openapi.Response{{Status: "201", Description: "Issued.", Schema: row, Headers: []openapi.Header{
				{Name: "Location", Description: "Path of the new code.", Schema: openapi.String}, etag}}},
			Bad: "No body, an unknown key, a value of the wrong type, a type other than email or phone, or an empty code.",
			Extra: []openapi.Response{
				{Status: "409", Problem: true, Description: "Idempotency-Key reused with a different body, a request with it is still in progress, or the database reports a conflict."},
				tooLarge}},
		{Method: "POST", Path: p + "/confirm", ID: "verification_code_confirm", Tag: "verification", Administrative: true,
			Summary:     "Confirm an e-mail address by its code",
			Description: "Spends the code of a letter and marks the e-mail address of its account as confirmed. Open to a service session only: a session of a person or of a public client is refused.",
			Body:        &openapi.Body{Required: true, Schema: confirm},
			OK:          openapi.OK200("Confirmed.", openapi.Schema{Name: "VerificationCodeConfirmed", Value: Confirmed{}, Mode: openapi.Row}),
			Bad:         "No body, an unknown key, a type other than email, a code that is missing or not a UUID, or a code that is not found, has expired or has been used.",
			Extra:       []openapi.Response{tooLarge}},
	}
}
