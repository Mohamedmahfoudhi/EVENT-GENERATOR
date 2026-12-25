import type { Program } from "@/lib/types";

/** The API receives image references instead of images, and the whole program at once. */
export function programRequest({ speakers, sessions, sponsors }: Program) {
  return {
    speakers: speakers.map(({ photo, ...s }) => ({ ...s, photo_id: photo?.id ?? null })),
    sessions,
    sponsors: sponsors.map(({ logo, ...s }) => ({ ...s, logo_id: logo?.id ?? null })),
  };
}

export const replaceAt = <T,>(list: T[], index: number, item: T) =>
  index < list.length ? list.map((old, i) => (i === index ? item : old)) : [...list, item];

export const removeAt = <T,>(list: T[], index: number) => list.filter((_, i) => i !== index);

function swap<T>(list: T[], a: number, b: number) {
  const out = [...list];
  [out[a], out[b]] = [out[b], out[a]];
  return out;
}

/** Sessions point to speakers by position, so moving speakers has to update the sessions. */
export function moveSpeaker(program: Program, from: number, to: number): Program {
  const next = (i: number) => (i === from ? to : i === to ? from : i);
  return {
    ...program,
    speakers: swap(program.speakers, from, to),
    sessions: program.sessions.map((s) => ({ ...s, speakers: s.speakers.map(next) })),
  };
}

export function removeSpeaker(program: Program, index: number): Program {
  return {
    ...program,
    speakers: removeAt(program.speakers, index),
    sessions: program.sessions.map((s) => ({
      ...s,
      speakers: s.speakers.filter((i) => i !== index).map((i) => (i > index ? i - 1 : i)),
    })),
  };
}

export const moveSponsor = (program: Program, from: number, to: number): Program => ({
  ...program,
  sponsors: swap(program.sponsors, from, to),
});
