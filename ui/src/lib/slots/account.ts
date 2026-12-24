import type { AccountSection } from '../account-sections.js';
import { devicesSection } from '../devices-section.js';

export type { AccountSection };

/** The app's own sections of the account page, in order: the person's signed-in devices (design spec 5.3). */
export const sections: AccountSection[] = [devicesSection];
