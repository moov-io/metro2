// Copyright 2020 The Moov Authors
// Use of this source code is governed by an Apache License
// license that can be found in the LICENSE file.

package lib

import (
	"strconv"

	"github.com/moov-io/metro2/pkg/utils"
)

// Field validation for the base segment, shared by BaseSegment and PackedBaseSegment.
//
// Validate() discovers the exported "Validate" + field name methods through reflection,
// so both types keep their own exported wrappers. Each wrapper delegates to a single
// unexported rule on *BaseSegment; PackedBaseSegment shares BaseSegment's underlying
// type, so (*BaseSegment)(r) converts without copying. Unexported rules are invisible
// to reflection and are never invoked twice.

const (
	baseSegmentRecordName       = "base segment"
	packedBaseSegmentRecordName = "packed base segment"
)

func (r *BaseSegment) validateCorrectionIndicator(recordName string) error {
	switch r.CorrectionIndicator {
	case CorrectionIndicatorOriginal, CorrectionIndicatorCorrection:
		return nil
	}
	return utils.NewErrInvalidValueOfField("correction indicator", recordName)
}

func (r *BaseSegment) validateIdentificationNumber(recordName string) error {
	if validFilledString(r.IdentificationNumber) {
		return utils.NewErrInvalidValueOfField("identification number", recordName)
	}
	return nil
}

func (r *BaseSegment) validatePortfolioType(recordName string) error {
	switch r.PortfolioType {
	case PortfolioTypeCredit, PortfolioTypeInstallment, PortfolioTypeMortgage, PortfolioTypeOpen, PortfolioTypeRevolving, PortfolioTypeLease:
		return nil
	}
	return utils.NewErrInvalidValueOfField("portfolio type", recordName)
}

func (r *BaseSegment) validateTermsDuration(recordName string) error {
	switch r.TermsDuration {
	case TermsDurationCredit, TermsDurationOpen, TermsDurationRevolving:
		return nil
	}
	_, err := strconv.Atoi(r.TermsDuration)
	if err != nil {
		return utils.NewErrInvalidValueOfField("terms duration", recordName)
	}
	return nil
}

func (r *BaseSegment) validateTermsFrequency(recordName string) error {
	switch r.TermsFrequency {
	case TermsFrequencyDeferred, TermsFrequencyPayment, TermsFrequencyWeekly, TermsFrequencyBiweekly,
		TermsFrequencySemimonthly, TermsFrequencyMonthly, TermsFrequencyBimonthly, TermsFrequencyQuarterly,
		TermsFrequencyTriAnnually, TermsFrequencySemiannually, TermsFrequencyAnnually, "":
		return nil
	}
	return utils.NewErrInvalidValueOfField("terms frequency", recordName)
}

func (r *BaseSegment) validatePaymentRating(recordName string) error {
	switch r.AccountStatus {
	case AccountStatus05, AccountStatus13, AccountStatus65, AccountStatus88, AccountStatus89, AccountStatus94, AccountStatus95:
		switch r.PaymentRating {
		case PaymentRatingCurrent, PaymentRatingPast30, PaymentRatingPast60, PaymentRatingPast90,
			PaymentRatingPast120, PaymentRatingPast150, PaymentRatingPast180, PaymentRatingCollection, PaymentRatingChargeOff:
			return nil
		}
		return utils.NewErrInvalidValueOfField("payment rating", recordName)
	}

	if r.PaymentRating == "" {
		return nil
	}
	return utils.NewErrInvalidValueOfField("payment rating", recordName)
}

// allowTooNewToRate exists because 'Z' (PaymentHistoryTooNew) was only ever added to
// the character-format validator; the packed validator still rejects it.
func (r *BaseSegment) validatePaymentHistoryProfile(recordName string, allowTooNewToRate bool) error {
	if len(r.PaymentHistoryProfile) != 24 {
		return utils.NewErrInvalidValueOfField("payment history profile", recordName)
	}
	for i := 0; i < len(r.PaymentHistoryProfile); i++ {
		switch r.PaymentHistoryProfile[i] {
		case PaymentHistoryPast0, PaymentHistoryPast30, PaymentHistoryPast60, PaymentHistoryPast90,
			PaymentHistoryPast120, PaymentHistoryPast150, PaymentHistoryPast180, PaymentHistoryNoPayment,
			PaymentHistoryNoPaymentMonth, PaymentHistoryZero, PaymentHistoryCollection,
			PaymentHistoryForeclosureCompleted, PaymentHistoryVoluntarySurrender, PaymentHistoryRepossession,
			PaymentHistoryChargeOff, PaymentHistoryNoHistory:
			continue
		case PaymentHistoryTooNew:
			if allowTooNewToRate {
				continue
			}
		}
		return utils.NewErrInvalidValueOfField("payment history profile", recordName)
	}
	return nil
}

func (r *BaseSegment) validateInterestTypeIndicator(recordName string) error {
	switch r.InterestTypeIndicator {
	case InterestIndicatorFixed, InterestIndicatorVariable, "":
		return nil
	}
	return utils.NewErrInvalidValueOfField("interest type indicator", recordName)
}

func (r *BaseSegment) validateTelephoneNumber(recordName string) error {
	return r.isPhoneNumber(r.TelephoneNumber, recordName)
}

// Social security number and date of birth may both be omitted only for business
// accounts (ECOA codes 2 and 5).
func (r *BaseSegment) missingSSNAndBirthDate() bool {
	if r.SocialSecurityNumber != 0 || !r.DateBirth.IsZero() {
		return false
	}
	return r.ECOACode != "2" && r.ECOACode != "5"
}

func (r *BaseSegment) validateSocialSecurityNumber(recordName string) error {
	if r.missingSSNAndBirthDate() {
		return utils.NewErrInvalidValueOfField("social security number", recordName)
	}
	return nil
}

func (r *BaseSegment) validateDateBirth(recordName string) error {
	if r.missingSSNAndBirthDate() {
		return utils.NewErrInvalidValueOfField("date birth", recordName)
	}
	return nil
}

func (r *BaseSegment) validateAccountStatus(recordName string) error {
	switch r.AccountStatus {
	case AccountStatusDF, AccountStatusDA, AccountStatus11, AccountStatus61, AccountStatus62,
		AccountStatus63, AccountStatus64, AccountStatus71, AccountStatus78, AccountStatus80,
		AccountStatus82, AccountStatus83, AccountStatus84, AccountStatus93, AccountStatus96,
		AccountStatus97, AccountStatus05, AccountStatus13, AccountStatus65, AccountStatus88,
		AccountStatus89, AccountStatus94, AccountStatus95:
		return nil
	}
	return utils.NewErrInvalidValueOfField("account status", recordName)
}

func (r *BaseSegment) validateAccountType(recordName string) error {
	switch r.AccountType {
	case AccountType00, AccountType01, AccountType02, AccountType03, AccountType04, AccountType05, AccountType06,
		AccountType07, AccountType08, AccountType0A, AccountType0C, AccountType0F, AccountType0G, AccountType10,
		AccountType11, AccountType12, AccountType13, AccountType15, AccountType17, AccountType18, AccountType19,
		AccountType20, AccountType25, AccountType26, AccountType29, AccountType2A, AccountType2C, AccountType37,
		AccountType3A, AccountType43, AccountType47, AccountType48, AccountType4D, AccountType50, AccountType5A,
		AccountType5B, AccountType65, AccountType66, AccountType67, AccountType68, AccountType69, AccountType6A,
		AccountType6B, AccountType6D, AccountType70, AccountType71, AccountType72, AccountType73, AccountType74,
		AccountType75, AccountType77, AccountType7A, AccountType7B, AccountType89, AccountType8A, AccountType8B,
		AccountType90, AccountType91, AccountType92, AccountType93, AccountType95, AccountType9A, AccountType9B:
		return nil
	}
	return utils.NewErrInvalidValueOfField("account type", recordName)
}

func (r *BaseSegment) validateSpecialComment(recordName string) error {
	switch r.SpecialComment {
	case SpecialCommentCodeBlank, SpecialCommentCodeB, SpecialCommentCodeC, SpecialCommentCodeH, SpecialCommentCodeI,
		SpecialCommentCodeM, SpecialCommentCodeO, SpecialCommentCodeS, SpecialCommentCodeV, SpecialCommentCodeAB,
		SpecialCommentCodeAC, SpecialCommentCodeAH, SpecialCommentCodeAI, SpecialCommentCodeAM, SpecialCommentCodeAN,
		SpecialCommentCodeAO, SpecialCommentCodeAP, SpecialCommentCodeAS, SpecialCommentCodeAT, SpecialCommentCodeAU,
		SpecialCommentCodeAV, SpecialCommentCodeAW, SpecialCommentCodeAX, SpecialCommentCodeAZ, SpecialCommentCodeBA,
		SpecialCommentCodeBB, SpecialCommentCodeBC, SpecialCommentCodeBD, SpecialCommentCodeBE, SpecialCommentCodeBF,
		SpecialCommentCodeBG, SpecialCommentCodeBH, SpecialCommentCodeBI, SpecialCommentCodeBJ, SpecialCommentCodeBK,
		SpecialCommentCodeBL, SpecialCommentCodeBN, SpecialCommentCodeBO, SpecialCommentCodeBP, SpecialCommentCodeBS,
		SpecialCommentCodeBT, SpecialCommentCodeCH, SpecialCommentCodeCI, SpecialCommentCodeCJ, SpecialCommentCodeCK,
		SpecialCommentCodeCL, SpecialCommentCodeCM, SpecialCommentCodeCN, SpecialCommentCodeCO, SpecialCommentCodeCP,
		SpecialCommentCodeCS, SpecialCommentCodeDE:
		return nil
	}
	return utils.NewErrInvalidValueOfField("special comment", recordName)
}

// BaseSegment field validators.

func (r *BaseSegment) ValidateCorrectionIndicator() error {
	return r.validateCorrectionIndicator(baseSegmentRecordName)
}

func (r *BaseSegment) ValidateIdentificationNumber() error {
	return r.validateIdentificationNumber(baseSegmentRecordName)
}

func (r *BaseSegment) ValidatePortfolioType() error {
	return r.validatePortfolioType(baseSegmentRecordName)
}

func (r *BaseSegment) ValidateTermsDuration() error {
	return r.validateTermsDuration(baseSegmentRecordName)
}

func (r *BaseSegment) ValidateTermsFrequency() error {
	return r.validateTermsFrequency(baseSegmentRecordName)
}

func (r *BaseSegment) ValidatePaymentRating() error {
	return r.validatePaymentRating(baseSegmentRecordName)
}

func (r *BaseSegment) ValidatePaymentHistoryProfile() error {
	return r.validatePaymentHistoryProfile(baseSegmentRecordName, true)
}

func (r *BaseSegment) ValidateInterestTypeIndicator() error {
	return r.validateInterestTypeIndicator(baseSegmentRecordName)
}

func (r *BaseSegment) ValidateTelephoneNumber() error {
	return r.validateTelephoneNumber(baseSegmentRecordName)
}

func (r *BaseSegment) ValidateSocialSecurityNumber() error {
	return r.validateSocialSecurityNumber(baseSegmentRecordName)
}

func (r *BaseSegment) ValidateDateBirth() error {
	return r.validateDateBirth(baseSegmentRecordName)
}

func (r *BaseSegment) ValidateAccountStatus() error {
	return r.validateAccountStatus(baseSegmentRecordName)
}

func (r *BaseSegment) ValidateAccountType() error {
	return r.validateAccountType(baseSegmentRecordName)
}

func (r *BaseSegment) ValidateSpecialComment() error {
	return r.validateSpecialComment(baseSegmentRecordName)
}

// PackedBaseSegment field validators.

func (r *PackedBaseSegment) ValidateCorrectionIndicator() error {
	return (*BaseSegment)(r).validateCorrectionIndicator(packedBaseSegmentRecordName)
}

func (r *PackedBaseSegment) ValidateIdentificationNumber() error {
	return (*BaseSegment)(r).validateIdentificationNumber(packedBaseSegmentRecordName)
}

func (r *PackedBaseSegment) ValidatePortfolioType() error {
	return (*BaseSegment)(r).validatePortfolioType(packedBaseSegmentRecordName)
}

func (r *PackedBaseSegment) ValidateTermsDuration() error {
	return (*BaseSegment)(r).validateTermsDuration(packedBaseSegmentRecordName)
}

func (r *PackedBaseSegment) ValidateTermsFrequency() error {
	return (*BaseSegment)(r).validateTermsFrequency(packedBaseSegmentRecordName)
}

func (r *PackedBaseSegment) ValidatePaymentRating() error {
	return (*BaseSegment)(r).validatePaymentRating(packedBaseSegmentRecordName)
}

func (r *PackedBaseSegment) ValidatePaymentHistoryProfile() error {
	return (*BaseSegment)(r).validatePaymentHistoryProfile(packedBaseSegmentRecordName, false)
}

func (r *PackedBaseSegment) ValidateInterestTypeIndicator() error {
	return (*BaseSegment)(r).validateInterestTypeIndicator(packedBaseSegmentRecordName)
}

func (r *PackedBaseSegment) ValidateTelephoneNumber() error {
	return (*BaseSegment)(r).validateTelephoneNumber(packedBaseSegmentRecordName)
}

// The packed SSN and date-of-birth errors have always reported "base segment";
// preserved here so error text is unchanged.
func (r *PackedBaseSegment) ValidateSocialSecurityNumber() error {
	return (*BaseSegment)(r).validateSocialSecurityNumber(baseSegmentRecordName)
}

func (r *PackedBaseSegment) ValidateDateBirth() error {
	return (*BaseSegment)(r).validateDateBirth(baseSegmentRecordName)
}

func (r *PackedBaseSegment) ValidateAccountStatus() error {
	return (*BaseSegment)(r).validateAccountStatus(packedBaseSegmentRecordName)
}

func (r *PackedBaseSegment) ValidateAccountType() error {
	return (*BaseSegment)(r).validateAccountType(packedBaseSegmentRecordName)
}

func (r *PackedBaseSegment) ValidateSpecialComment() error {
	return (*BaseSegment)(r).validateSpecialComment(packedBaseSegmentRecordName)
}
