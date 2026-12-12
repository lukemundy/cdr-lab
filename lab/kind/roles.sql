-- Each service's pod runs its migrations and its seed without a grant step between them, so the roles must exist first.

CREATE ROLE register_app NOLOGIN;
CREATE ROLE dataholder_app NOLOGIN;
CREATE ROLE datarecipient_app NOLOGIN;
