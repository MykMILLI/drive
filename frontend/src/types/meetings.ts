export type MeetingPriority = "must" | "should" | "fyi";
export type MeetingStatus = "draft" | "running" | "done";

/** A question that must be answered (pick an option, then Save) before an item can be crossed off. */
export interface MeetingQuestion {
  id: string;
  text: string;
  options: string[];
  answer: string;
  saved: boolean;
}

export interface MeetingFollowUp {
  needed: boolean;
  owner: string;
  text: string;
  due: string;
}

/** One thing to cover, shown as short bullet points (not a paragraph). */
export interface MeetingItem {
  id: string;
  topic: string;
  office: string;
  priority: MeetingPriority;
  points: string[];
  covered: boolean;
  questions: MeetingQuestion[];
  followUp: MeetingFollowUp;
  /** Id of the project parent this item was generated from, if any. */
  fromParentId?: string;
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
  /** YYYY-MM-DD */
  date: string;
  /** HH:MM, optional */
  time: string;
  location: string;
  /** Project this meeting's runner is generated from ("" for none). */
  projectId: string;
  attendees: string[];
  items: MeetingItem[];
  /** Who gets the recap: picked each time, from the address book. */
  recipients: string[];
  status: MeetingStatus;
  createdAt: number;
  updatedAt: number;
}
