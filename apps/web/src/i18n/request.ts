import { getRequestConfig } from 'next-intl/server';
import messages from '@/shared/i18n/messages/id-ID.json';

// MVP 1 ships one locale (id-ID, PRD NFR-06); keys are grouped by feature.
export default getRequestConfig(async () => ({ locale: 'id-ID', messages, timeZone: 'Asia/Jakarta' }));
