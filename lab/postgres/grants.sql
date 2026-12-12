-- The migrations create these roles, so the lab runs this file after them, at each start.

GRANT register_app TO register;
-- Roles are global to the server, so wattle-bank's migrations, which run with no profile, create the role for the
-- all-banks profile's banks too. sorrel's migrations create the role for basalt too.
GRANT dataholder_app TO wattle_bank, redgum_bank, harbour_bank, kestrel_bank;
GRANT datarecipient_app TO sorrel, basalt;
