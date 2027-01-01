export type User = {
  uuid: string;
  username: string;
  files: string[];
};

export type FileEntry = {
  uuid: string;
  title?: string;
  content?: string;
};

export type RititFile = FileEntry & {
  title: string;
  content: string;
};
