import { execFile } from "node:child_process";
import { promisify } from "node:util";

const execFileAsync = promisify(execFile);

export interface CommandOptions {
  timeoutMs?: number;
}

export interface CommandResult {
  code: number;
  stderr: string;
  stdout: string;
}

export async function runCommand(
  file: string,
  args: string[],
  options: CommandOptions = {},
): Promise<string> {
  const { stderr, stdout } = await execFileAsync(file, args, {
    killSignal: "SIGKILL",
    timeout: options.timeoutMs,
  });

  if (stderr.trim().length > 0) {
    console.warn(stderr.trim());
  }

  return stdout;
}

export async function runCommandDetailed(
  file: string,
  args: string[],
  options: CommandOptions = {},
): Promise<CommandResult> {
  try {
    const { stderr, stdout } = await execFileAsync(file, args, {
      killSignal: "SIGKILL",
      timeout: options.timeoutMs,
    });

    return {
      code: 0,
      stderr,
      stdout,
    };
  } catch (error: unknown) {
    if (!(error instanceof Error)) {
      throw error;
    }

    const details = error as Error & {
      code?: number;
      stderr?: string;
      stdout?: string;
    };

    return {
      code: Number(details.code ?? 1),
      stderr: details.stderr ?? "",
      stdout: details.stdout ?? "",
    };
  }
}

export function toErrorMessage(error: unknown): string {
  if (error instanceof Error) {
    return error.message;
  }

  return "Unknown error.";
}
