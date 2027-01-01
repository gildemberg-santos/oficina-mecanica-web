import { PANEL_TOPICS } from './panel'
import { PUBLIC_TOPICS } from './public'

export const TOPICS = { ...PUBLIC_TOPICS, ...PANEL_TOPICS }
export type TopicKey = keyof typeof TOPICS
