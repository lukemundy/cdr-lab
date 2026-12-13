package app

// ParticipantSort has keys that only some participant lists accept.
type ParticipantSort string

const (
	SortByName                 ParticipantSort = "name"
	SortByAccreditationNumber  ParticipantSort = "accreditation-number"
	SortByStatus               ParticipantSort = "status"
	SortByBrandCount           ParticipantSort = "brand-count"
	SortBySoftwareProductCount ParticipantSort = "software-product-count"
)
