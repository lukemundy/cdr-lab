# Mock CDR Register: Participants

This area describes the Register's participant model: the participants, their fields and statuses, the status rules and the cascades of a status change.

## Participants

Each row describes one kind of participant record, with its parent and status values.

| ID | Record | Parent | Status values | Source |
|---|---|---|---|---|
| <a id="reg-0200"></a>**REG-0200** | Data holder legal entity | None | ACTIVE, REMOVED | [CDS: Register API schemas][cds-register-schemas]; [CDS: CDR Federation][cds-federation] |
| <a id="reg-0201"></a>**REG-0201** | Data holder brand | Data holder legal entity | ACTIVE, INACTIVE, REMOVED | [CDS: Register API schemas][cds-register-schemas]; [CDS: CDR Federation][cds-federation] |
| <a id="reg-0202"></a>**REG-0202** | Data recipient legal entity | None | ACTIVE, SUSPENDED, REVOKED, SURRENDERED | [CDS: Register API schemas][cds-register-schemas]; [CDS: CDR Federation][cds-federation] |
| <a id="reg-0203"></a>**REG-0203** | Data recipient brand | Data recipient legal entity | ACTIVE, INACTIVE, REMOVED | [CDS: Register API schemas][cds-register-schemas]; [CDS: CDR Federation][cds-federation] |
| <a id="reg-0204"></a>**REG-0204** | Software product | Data recipient brand | ACTIVE, INACTIVE, REMOVED | [CDS: Register API schemas][cds-register-schemas]; [CDS: CDR Federation][cds-federation] |

## Fields

The Register checks a participant record's fields each time it receives one, for example from the [load](deployment.md#reg-0900) or from the [operator interface](operator-interface.md#reg-0800).

- <a id="reg-0205"></a>**REG-0205** A data holder legal entity's name has 36 characters or fewer, and the Register refuses a longer name. The load refuses a data holder with a 37-character name, for example. ([CDS: Register API schemas][cds-register-schemas]; [Judgement: a data holder name of 36 characters at most](#reg-0260))
- <a id="reg-0206"></a>**REG-0206** A data holder brand has one or more industries. Each industry is one of `banking`, `energy`, `non-bank-lending` and `telco`. ([CDS: Get Data Holder Brands][cds-get-dh-brands])
- <a id="reg-0207"></a>**REG-0207** A data holder brand has endpoints, a JWKS endpoint and an optional brand group. The endpoints are the public, product, resource, infosec and extension base URIs and the website URI. ([CDS: Participant Endpoints][cds-participant-endpoints]; [CDS: Get Data Holder Brands][cds-get-dh-brands])
- <a id="reg-0208"></a>**REG-0208** A data holder brand has a `dataHolderBrandId`, an `interimId` or both. ([ACCC Developer Portal: Get Data Holder Brands Summary][accc-brands-summary])
- <a id="reg-0209"></a>**REG-0209** A data holder brand that shares only product data has no `dataHolderBrandId`. ([ACCC Developer Portal: Get Data Holder Brands Summary][accc-brands-summary])
- <a id="reg-0210"></a>**REG-0210** A data holder brand without a `dataHolderBrandId` needs only its public details: name, logo, industries, status and public base URI. The load accepts such a brand without a resource base URI, for example. ([CDS: Register API schemas][cds-register-schemas]; [Judgement: only the public details for a brand of product data](#reg-0261))
- <a id="reg-0211"></a>**REG-0211** A data recipient legal entity has an accreditation number and an accreditation level. The level is `UNRESTRICTED` or `SPONSORED`. ([CDS: Get Data Recipients][cds-get-drs])
- <a id="reg-0212"></a>**REG-0212** A software product has the metadata that its SSA contains. ([CDS: SSA Definition][cds-ssa-definition])
  - name and description
  - client URI and logo URI
  - redirect URIs and sector identifier URI
  - terms of service URI and policy URI
  - JWKS URI, revocation URI and recipient base URI
  - scopes
- <a id="reg-1496"></a>**REG-1496** A software product's scopes contain `openid` and `profile`, and the Register refuses a list without them. The load refuses a software product with only `openid` and `bank:accounts.basic:read`, for example. ([CDS: SSA Definition][cds-ssa-definition])
- <a id="reg-1497"></a>**REG-1497** The Register refuses a list of scopes that contains an empty value. ([CDS: SSA Definition][cds-ssa-definition]; [RFC 6749, section 3.3][rfc6749-scope])
- <a id="reg-0213"></a>**REG-0213** A software product has a list of the client certificates that the Register trusts for it. [A client certificate issue adds the certificate to this list](certificate-management.md#reg-0610). ([ACCC Developer Portal: Token Endpoint][accc-token])
- <a id="reg-0214"></a>**REG-0214** When a CDS Register schema sets a `maxLength` on a text field, the field has that limit in characters, and the Register refuses a longer value. ([CDS: Register API schemas][cds-register-schemas])
- <a id="reg-0215"></a>**REG-0215** Each URI field of a participant is an absolute URI with the `https` scheme and a host. The Register refuses any other value. ([CDS: Common field types][cds-common-field-types]; [CDS: RegistrationProperties schema][cds-dcr-schemas]; [Judgement: only `https` in a URI field](#reg-0262))
  - each logo URI
  - each endpoint and the JWKS endpoint of a data holder brand
  - each URI of a software product, including each redirect URI
- <a id="reg-0216"></a>**REG-0216** Each URI field of a participant has 1000 characters or fewer, and the Register refuses a longer value. ([CDS: Register API schemas][cds-register-schemas]; [Judgement: 1000 characters for each URI field](#reg-0263))
- <a id="reg-0217"></a>**REG-0217** A URI field has only URI characters, and the Register refuses a value with any other character, for example a space. ([CDS: Common field types][cds-common-field-types]; [RFC 3986, section 2][rfc3986-2])
- <a id="reg-0218"></a>**REG-0218** An optional URI field with no value is valid. For example, a software product with no policy URI is valid. ([CDS: SSA Definition][cds-ssa-definition])

## Identifiers

- <a id="reg-0219"></a>**REG-0219** Each identifier of a participant record is a string of 36 characters or fewer. ([CDS: Register API schemas][cds-register-schemas])
- <a id="reg-0220"></a>**REG-0220** The Register accepts an identifier in any format within the limit of 36 characters, and does not issue identifiers. The load accepts the identifier `dhb-1`, for example. ([CDS: Register API schemas][cds-register-schemas]; [Judgement: identifiers from the operator in each format](#reg-0264))
- <a id="reg-0221"></a>**REG-0221** Each identifier is unique across all participant records, not only across records of one kind. For example, no software product has a data holder brand's identifier. ([Judgement: each identifier is unique across all participant records](#reg-0265))

## Status transitions

- <a id="reg-0222"></a>**REG-0222** A data recipient legal entity changes status only with these transitions. ([CDS: Participant Statuses][cds-participant-statuses])
  - ACTIVE to SUSPENDED, REVOKED or SURRENDERED
  - SUSPENDED to ACTIVE, REVOKED or SURRENDERED
  - REVOKED to ACTIVE
  - SURRENDERED is final
- <a id="reg-0223"></a>**REG-0223** A software product changes status only with these transitions. ([CDS: Participant Statuses][cds-participant-statuses])
  - ACTIVE to INACTIVE or REMOVED
  - INACTIVE to ACTIVE or REMOVED
  - REMOVED is final
- <a id="reg-0224"></a>**REG-0224** A data holder legal entity changes status only from ACTIVE to REMOVED. REMOVED is final. ([CDS: Participant Statuses][cds-participant-statuses]; [Judgement: a data holder legal entity changes only from ACTIVE to REMOVED](#reg-0266))
- <a id="reg-0225"></a>**REG-0225** A data holder brand and a data recipient brand change status only with a software product's transitions. ([CDS: Participant Statuses][cds-participant-statuses]; [Judgement: a brand has the transitions of a software product](#reg-0267))
- <a id="reg-0226"></a>**REG-0226** The Register never returns a status value that is not in the [participant records](#reg-0200). ([CDS: Participant Statuses][cds-participant-statuses])

## Cascades

- <a id="reg-0227"></a>**REG-0227** When a data recipient legal entity becomes SUSPENDED, each of its ACTIVE software products becomes INACTIVE at the same time. ([CDS: Status Mapping][cds-status-mapping])
- <a id="reg-0228"></a>**REG-0228** When a data recipient legal entity becomes REVOKED or SURRENDERED, each of its software products that is not REMOVED becomes REMOVED at the same time. ([CDS: Status Mapping][cds-status-mapping])
- <a id="reg-0229"></a>**REG-0229** When a data recipient legal entity is SUSPENDED, REVOKED or SURRENDERED, none of its software products is ACTIVE. ([CDS: Status Mapping][cds-status-mapping])
- <a id="reg-0230"></a>**REG-0230** A software product can change status without a change to its data recipient: the lab operator can make one software product INACTIVE while its data recipient stays ACTIVE. ([CDS: Data Holder Responsibilities][cds-dh-responsibilities])
- <a id="reg-0231"></a>**REG-0231** When a data holder legal entity becomes REMOVED, each of its brands that is not REMOVED becomes REMOVED at the same time. ([Judgement: a brand status and a data holder removal cascade to the child records](#reg-0268))
- <a id="reg-0232"></a>**REG-0232** When a data recipient brand becomes INACTIVE, each of its ACTIVE software products becomes INACTIVE at the same time. ([CDS: Status Mapping][cds-status-mapping]; [Judgement: a brand status and a data holder removal cascade to the child records](#reg-0268))
- <a id="reg-0233"></a>**REG-0233** When a data recipient brand becomes REMOVED, each of its software products that is not REMOVED becomes REMOVED at the same time. ([CDS: Status Mapping][cds-status-mapping]; [Judgement: a brand status and a data holder removal cascade to the child records](#reg-0268))
- <a id="reg-0234"></a>**REG-0234** When a data recipient brand becomes ACTIVE, its software products do not change. ([Judgement: a brand status and a data holder removal cascade to the child records](#reg-0268))
- <a id="reg-0235"></a>**REG-0235** A record is never more active than its parent. ([Judgement: a record is not more active than its parent](#reg-0269))
  - A software product of an INACTIVE data recipient brand is INACTIVE or REMOVED.
  - A software product of a REMOVED data recipient brand is REMOVED.
  - A brand of a REMOVED data holder legal entity is REMOVED.

## Removal

- <a id="reg-0236"></a>**REG-0236** The Register never issues the identifier of a REMOVED software product again. ([CDR Support: Removed software product][support-removed-sp])
- <a id="reg-0237"></a>**REG-0237** The Register deletes no participant record. A removal changes the status to REMOVED, and the identifier stays in use. ([Judgement: a removal is a change of status](#reg-0270))

## Judgements

### <a id="reg-0260"></a>REG-0260 A data holder name of 36 characters at most

- Kind: choice
- Basis: Step 1. The `LegalEntityDetail` schema of Get Data Holder Brands sets `maxLength: 36` ([CDS: Register API schemas][cds-register-schemas]). This is shorter than the limit on the other name fields and is possibly a defect in the CDS.
- Reason: The Register cannot return a longer name in a valid response, so it refuses the name when it receives it.

### <a id="reg-0261"></a>REG-0261 Only the public details for a brand of product data

- Kind: choice
- Basis: Step 1. Get Data Holder Brands returns a brand's secure endpoints and requires `dataHolderBrandId` ([CDS: Register API schemas][cds-register-schemas]).
- Reason: A brand that shares only product data has no secure endpoints, so it needs no value for them.

### <a id="reg-0262"></a>REG-0262 Only `https` in a URI field

- Kind: choice
- Basis: Step 3.2. `URIString` permits any scheme ([CDS: Common field types][cds-common-field-types]), but all HTTP calls use HTTPS ([CDS: Transaction Security][cds-transaction-security]), a FAPI authorisation server refuses a redirect URI with any other scheme ([FAPI 1.0 Advanced, section 5.2.2][fapi-as]), and a sector identifier URI uses `https` ([OIDC Core, section 8.1][oidc-pairwise]).
- Reason: A data holder cannot use an endpoint or a registration with any other scheme, so the Register refuses the value when the lab operator submits it. A logo, a client URI and a policy are web pages for a consumer. One rule for every URI field is simpler.

### <a id="reg-0263"></a>REG-0263 1000 characters for each URI field

- Kind: choice
- Basis: Step 3.3. The Register schemas set `maxLength: 1000` on each logo URI and each endpoint ([CDS: Register API schemas][cds-register-schemas]). The RegistrationProperties schema sets no limit on a software product's other URIs ([CDS: RegistrationProperties schema][cds-dcr-schemas]).
- Reason: One limit for every URI field is simpler, and the seed data's URIs are much shorter.

### <a id="reg-0264"></a>REG-0264 Identifiers from the operator in each format

- Kind: choice
- Basis: Step 3.3. The CDS requires a string of 36 characters or fewer and defines no format ([CDS: Register API schemas][cds-register-schemas]). The lab operator supplies each identifier ([Judgement: the lab operator gives the identifiers](operator-interface.md#reg-0889)).
- Reason: A lab service receives its identifiers in its configuration, so the operator must supply known values. A format check adds no value in the lab, and a short value is easier to read in a test. A GUID is the usual value.

### <a id="reg-0265"></a>REG-0265 Each identifier is unique across all participant records

- Kind: choice
- Basis: Step 3.3. The CDS does not say whether an identifier is unique across kinds of records ([CDS: Register API schemas][cds-register-schemas]).
- Reason: The operator supplies each identifier, so two records of different kinds can receive the same value by mistake. The rule prevents a mix-up between records.

### <a id="reg-0266"></a>REG-0266 A data holder legal entity changes only from ACTIVE to REMOVED

- Kind: choice
- Basis: Step 3.3. The CDS has no state diagram for data holders ([CDS: Participant Statuses][cds-participant-statuses]).
- Reason: The CDS diagrams make REMOVED final for a software product, so REMOVED means the same for every record. A data holder legal entity has no INACTIVE status, so its only change is to REMOVED. A REMOVED identifier is then never reused, as for a software product ([CDR Support: Removed software product][support-removed-sp]).

### <a id="reg-0267"></a>REG-0267 A brand has the transitions of a software product

- Kind: choice
- Basis: Step 3.3. The CDS has no state diagram for brands ([CDS: Participant Statuses][cds-participant-statuses]).
- Reason: A brand has the same three status values as a software product. The same transitions give each value the same meaning for every record.

### <a id="reg-0268"></a>REG-0268 A brand status and a data holder removal cascade to the child records

- Kind: choice
- Basis: Step 3.3. The CDS cascades only a data recipient status ([CDS: Status Mapping][cds-status-mapping]).
- Reason: The same cascade for a brand and for a data holder keeps the rule that a record is no more active than its parent. Changing only the brand's status would break that rule.

### <a id="reg-0269"></a>REG-0269 A record is not more active than its parent

- Kind: choice
- Basis: Step 3.1. The CDS sets no rule for brands ([CDS: Participant Statuses][cds-participant-statuses]).
- Reason: A brand that is not active cannot share data, so its children cannot share data either.

### <a id="reg-0270"></a>REG-0270 A removal is a change of status

- Kind: choice
- Basis: Step 3.3. The Register never issues the identifier of a REMOVED software product again ([CDR Support: Removed software product][support-removed-sp]), and the events of each participant stay ([ADR 0003][adr-0003]).
- Reason: The same rule for every identifier is simpler, and a record that stays keeps its history.

[accc-brands-summary]: https://consumerdataright.atlassian.net/wiki/spaces/DP/pages/29851982
[accc-token]: https://consumerdataright.atlassian.net/wiki/spaces/DP/pages/30081139
[adr-0003]: ../../../docs/adr/0003-event-sourcing.md
[cds-common-field-types]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#common-field-types
[cds-dcr-schemas]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#tocSregistrationproperties
[cds-dh-responsibilities]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#data-holder-responsibilities
[cds-federation]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#cdr-federation
[cds-get-dh-brands]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#cdr-register-api_get-data-holder-brands
[cds-get-drs]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#cdr-register-api_get-data-recipients
[cds-participant-endpoints]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#participant-endpoints
[cds-participant-statuses]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#participant-statuses
[cds-register-schemas]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#cdr-register-api-schemas
[rfc6749-scope]: https://www.rfc-editor.org/rfc/rfc6749#section-3.3
[cds-ssa-definition]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#ssa-definition
[cds-status-mapping]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#status-mapping
[cds-transaction-security]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#transaction-security
[fapi-as]: https://openid.net/specs/openid-financial-api-part-2-1_0.html#authorization-server
[oidc-pairwise]: https://openid.net/specs/openid-connect-core-1_0.html#PairwiseAlg
[rfc3986-2]: https://www.rfc-editor.org/rfc/rfc3986#section-2
[support-removed-sp]: https://cdr-support.zendesk.com/hc/en-us/articles/900001657906
