import type { AttachedLink } from "@/utils/links";

/** H high, MH medium-high, M medium, ML medium-low, L low, U none set. */
export type MeetingPriority = "H" | "MH" | "M" | "ML" | "L" | "U";
export type MeetingSection =
  | "priorities"
  | "wins"
  | "roadblocks"
  | "opportunities"
  | "roadmap";
export type MeetingStatus = "draft" | "running" | "done";
export type MeetingTheme = "millitop" | "cdm" | "light";

export interface MeetingOption {
  t: string;
  /** Picking this answer means a follow-up is needed. */
  fu: boolean;
}

/** A question to settle in the meeting: pick an option, then Save. */
export interface MeetingQuestion {
  id: string;
  text: string;
  options: MeetingOption[];
  /** Saved answer (the option text), or null while open. */
  answer: string | null;
  at?: number;
}

/** One line of what you will say. Tick it off as you go. */
export interface MeetingLine {
  t: string;
  d: boolean;
}

export interface MeetingItem {
  id: string;
  name: string;
  section: MeetingSection;
  office: string;
  priority: MeetingPriority;
  due: string;
  status: string;
  roadblock: string;
  lines: MeetingLine[];
  questions: MeetingQuestion[];
  /** This item needs a follow-up before it can be crossed off. */
  needsFollowup: boolean;
  done: boolean;
  order: number;
  /** Project parent this item was generated from, if any. */
  fromParentId?: string;
  /** Web links, documents and videos for this point. */
  links: AttachedLink[];
}

export interface MeetingFollowUp {
  id: string;
  itemId: string;
  from: string;
  text: string;
  owner: string;
  due: string;
  done: boolean;
  ts: number;
  /** Somewhere to be to get it done (an errand, a site visit). */
  place?: string;
  /** When to be there: YYYY-MM-DD and HH:MM. */
  date?: string;
  time?: string;
  /** The person chose to show this on the family calendar. */
  calendar?: boolean;
}

/** Someone in the address book. */
export interface Contact {
  email: string;
  name: string;
  /** How many times they were picked for a recap (for quick recall). */
  uses: number;
  /** When they were last picked (ms since epoch). */
  last: number;
}

export interface Meeting {
  id: string;
  title: string;
  /** Free text such as "Thu Dec 3, 2026", or YYYY-MM-DD. */
  date: string;
  time: string;
  minutes: number;
  audience: string;
  /** Project this meeting's runner is generated from ("" for none). */
  projectId: string;
  items: MeetingItem[];
  followups: MeetingFollowUp[];
  /** Who gets the recap: picked each time, from the address book. */
  recipients: string[];
  /** Web links, documents and videos for the whole meeting. */
  links: AttachedLink[];
  status: MeetingStatus;
  createdAt: number;
  updatedAt: number;
}
