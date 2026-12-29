import raw from './generated.json';

export type BacklogState = 'pending' | 'active' | 'done' | 'archive';

export interface BacklogItem {
  id: string;
  state: BacklogState;
  title: string;
  priority: string;
  section: string;
  resolution: string;
}

export interface GeneratedData {
  modulePath: string;
  goVersion: string;
  latestTag: string;
  cliCommandCount: number;
  cliCommands: string[];
  mcpToolCount: number;
  mcpReadToolCount: number;
  mcpWriteToolCount: number;
  mcpTools: string[];
  mcpResourceUri: string;
  mcpSchemaCount: number;
  yamlSchemaCount: number;
  guideCount: number;
  testFileCount: number;
  backlogTotal: number;
  stateCounts: Record<BacklogState, number>;
  backlogItems: BacklogItem[];
  generatedFrom: {
    module: string;
    tag: string;
    go: string;
  };
}

export const data = raw as GeneratedData;
