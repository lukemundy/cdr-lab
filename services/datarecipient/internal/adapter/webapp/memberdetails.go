package webapp

import (
	"context"
	"net/http"
	"time"

	"github.com/lukemundy/cdr-lab/pkg/platform/jsonhttp"
	"github.com/lukemundy/cdr-lab/pkg/platform/problem"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/domain"
)

// MemberDetails gives a domain.ValidationError from Save for details that do not obey the rules.
type MemberDetails interface {
	Read(ctx context.Context, memberID int64) (domain.MemberDetails, bool, error)
	Save(ctx context.Context, memberID int64, form domain.MemberDetailsForm) error
}

// memberDetailsBody is the body of the read and of the save. The family name is empty when oneName is true.
type memberDetailsBody struct {
	GivenNames   string `json:"givenNames"`
	FamilyName   string `json:"familyName"`
	OneName      bool   `json:"oneName"`
	DateOfBirth  string `json:"dateOfBirth"`
	MobileNumber string `json:"mobileNumber"`
	Unit         string `json:"unit"`
	StreetNumber string `json:"streetNumber"`
	StreetName   string `json:"streetName"`
	Suburb       string `json:"suburb"`
	State        string `json:"state"`
	Postcode     string `json:"postcode"`
}

func readMemberDetails(details MemberDetails, s sessions) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		memberID, ok := s.SubjectOf(r)
		if !ok {
			s.refuse(w, r)
			return
		}

		d, found, err := details.Read(r.Context(), memberID)

		switch {
		case err != nil:
			failed(r, err)
			problem.WriteUnexpected(w, r, err, "We could not get your details. Try again in a few minutes.")
		case !found:
			problem.Write(w, http.StatusNotFound, "You have not given your details.")
		default:
			jsonhttp.Write(w, http.StatusOK, memberDetailsBody{
				GivenNames:   d.GivenNames,
				FamilyName:   d.FamilyName,
				OneName:      d.OneName(),
				DateOfBirth:  d.DateOfBirth.Format(time.DateOnly),
				MobileNumber: d.MobileNumber,
				Unit:         d.Unit,
				StreetNumber: d.StreetNumber,
				StreetName:   d.StreetName,
				Suburb:       d.Suburb,
				State:        d.State,
				Postcode:     d.Postcode,
			})
		}
	}
}

func saveMemberDetails(details MemberDetails, s sessions) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		memberID, ok := s.SubjectOf(r)
		if !ok {
			setOutcome(r, outcomeRefused)
			s.refuse(w, r)

			return
		}

		var body memberDetailsBody
		if err := jsonhttp.Decode(http.MaxBytesReader(w, r.Body, maxBodyBytes), &body); err != nil {
			setOutcome(r, outcomeRefused)
			problem.WriteBodyRefusal(w, err, badBody)

			return
		}

		err := details.Save(r.Context(), memberID, domain.MemberDetailsForm(body))

		switch {
		case err == nil:
			setOutcome(r, outcomeSucceeded)
			w.WriteHeader(http.StatusNoContent)
		case writeValidation(w, r, err):
		default:
			failed(r, err)
			problem.WriteUnexpected(w, r, err, "We could not save your details. Try again in a few minutes.")
		}
	}
}
