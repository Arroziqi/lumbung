// Public API of the household feature (frontend architecture §2.1). Other code imports only
// from this file. Mirrors the backend module of the same name.
export { householdKeys, useCreateHousehold, useHousehold, useMyHouseholds, type Household } from './api/households';
export { householdHome } from './model/schemas';
export { HomeRedirect } from './ui/home-redirect';
export { HouseholdShell } from './ui/household-shell';
export { InvitePage } from './ui/invite';
export { MembersPage } from './ui/members';
export { Onboarding } from './ui/onboarding';
export { OverviewEmpty } from './ui/overview';
export { HouseholdSettings, SettingsIndex } from './ui/settings';
