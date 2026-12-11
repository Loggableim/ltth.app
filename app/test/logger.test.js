'use strict';

const childProcess = require('child_process');
const fs = require('fs');
const os = require('os');
const path = require('path');

const GUARD_FLAG = Symbol.for('ltth.stdioEpipeGuardInstalled');
const STDIO_STREAMS = ['stdout', 'stderr'];

function guardListeners(stream) {
  return stream.listeners('error').filter((listener) => listener.name === 'handleStdioError');
}

function resetStdioGuard() {
  for (const streamName of STDIO_STREAMS) {
    for (const listener of guardListeners(process[streamName])) {
      process[streamName].removeListener('error', listener);
    }
  }
  delete process[GUARD_FLAG];
}

function loadLogger() {
  const write = jest.spyOn(process.stdout, 'write').mockImplementation(() => true);
  try {
    return require('../modules/logger');
  } finally {
    write.mockRestore();
  }
}

function describeLoggerInProcess(logsDir) {
  const result = childProcess.spawnSync(process.execPath, ['-e', `
    const logger = require('./modules/logger');
    const description = {
      transports: logger.transports.map((transport) => transport.name || transport.constructor.name),
      exceptionHandlers: logger.exceptions.handlers.size,
      rejectionHandlers: logger.rejections.handlers.size
    };
    process.stdout.write('LOGGER_DESCRIPTION ' + JSON.stringify(description));
    logger.close();
  `], {
    cwd: path.join(__dirname, '..'),
    env: { ...process.env, NODE_ENV: '', JEST_WORKER_ID: '', LTTH_LOG_DIR: logsDir },
    encoding: 'utf8',
    stdio: ['ignore', 'pipe', 'pipe'],
    timeout: 20000
  });
  if (result.error) throw result.error;
  expect(result.status).toBe(0);
  const line = result.stdout.split(/\r?\n/).find((candidate) => candidate.startsWith('LOGGER_DESCRIPTION '));
  expect(line).toEqual(expect.any(String));
  return JSON.parse(line.slice('LOGGER_DESCRIPTION '.length));
}

describe('logger module', () => {
  let tempDir;
  let previousLogDir;

  beforeEach(() => {
    jest.resetModules();
    resetStdioGuard();
    tempDir = fs.mkdtempSync(path.join(os.tmpdir(), 'ltth-logger-'));
    previousLogDir = process.env.LTTH_LOG_DIR;
    process.env.LTTH_LOG_DIR = path.join(tempDir, 'logs');
  });

  afterEach(() => {
    if (previousLogDir === undefined) {
      delete process.env.LTTH_LOG_DIR;
    } else {
      process.env.LTTH_LOG_DIR = previousLogDir;
    }
    fs.rmSync(tempDir, { recursive: true, force: true });
  });

  test('registers the stdio EPIPE guard once per process', () => {
    for (const streamName of STDIO_STREAMS) {
      expect(guardListeners(process[streamName])).toHaveLength(0);
    }

    loadLogger();

    expect(process[GUARD_FLAG]).toBe(true);
    for (const streamName of STDIO_STREAMS) {
      expect(guardListeners(process[streamName])).toHaveLength(1);
    }

    loadLogger();
    loadLogger();

    for (const streamName of STDIO_STREAMS) {
      expect(guardListeners(process[streamName])).toHaveLength(1);
    }
  });

  test('keeps only the console transport under Jest', () => {
    const logger = loadLogger();

    expect(logger.transports.map((transport) => transport.name || transport.constructor.name)).toEqual(['console']);
    expect(logger.exceptions.handlers.size).toBe(0);
    expect(logger.rejections.handlers.size).toBe(0);
    expect(fs.readdirSync(process.env.LTTH_LOG_DIR)).toEqual([]);

    const write = jest.spyOn(process.stdout, 'write').mockImplementation(() => true);
    try {
      logger.info('logger test message');
      expect(write).toHaveBeenCalledWith(expect.stringContaining('logger test message'));
    } finally {
      write.mockRestore();
    }
  });

  test('opens the file transports and exception handlers outside tests', () => {
    expect(describeLoggerInProcess(path.join(tempDir, 'runtime-logs'))).toEqual({
      transports: ['console', 'dailyRotateFile', 'dailyRotateFile', 'ExceptionStream', 'RejectionStream'],
      exceptionHandlers: 1,
      rejectionHandlers: 1
    });
  });
});
