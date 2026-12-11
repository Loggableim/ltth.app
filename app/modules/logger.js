/**
 * Logger Module - Winston-based logging system
 *
 * Features:
 * - Multiple log levels (error, warn, info, debug)
 * - Daily log rotation
 * - Console + File logging
 * - Colorized output
 * - Structured logging
 */

const winston = require('winston');
const DailyRotateFile = require('winston-daily-rotate-file');
const path = require('path');
const fs = require('fs');
const { archiveStartupLogs, getRootLogsDir } = require('./log-paths');

// Ensure logs directory exists
const archiveResult = archiveStartupLogs();
const logsDir = getRootLogsDir();
if (!fs.existsSync(logsDir)) {
  fs.mkdirSync(logsDir, { recursive: true });
}

// Custom format for console output
const consoleFormat = winston.format.combine(
  winston.format.colorize(),
  winston.format.timestamp({ format: 'YYYY-MM-DD HH:mm:ss' }),
  winston.format.printf(({ timestamp, level, message, ...meta }) => {
    let msg = `${timestamp} [${level}]: ${message}`;
    if (Object.keys(meta).length > 0) {
      msg += ` ${JSON.stringify(meta)}`;
    }
    return msg;
  })
);

// Custom format for file output
const fileFormat = winston.format.combine(
  winston.format.timestamp({ format: 'YYYY-MM-DD HH:mm:ss' }),
  winston.format.errors({ stack: true }),
  winston.format.json()
);

// Jest workers re-evaluate this module for every isolated module registry, so
// file streams and timers stay closed there. Runtime behaviour is unchanged.
const isTestRuntime = process.env.NODE_ENV === 'test' || Boolean(process.env.JEST_WORKER_ID);

// Daily rotate file transport for all logs
function createDailyRotateFileTransport() {
  return new DailyRotateFile({
    filename: path.join(logsDir, 'app-%DATE%.log'),
    datePattern: 'YYYY-MM-DD',
    maxSize: '20m',
    maxFiles: '14d',
    format: fileFormat,
    level: 'info'
  });
}

// Daily rotate file transport for errors only
function createErrorRotateFileTransport() {
  return new DailyRotateFile({
    filename: path.join(logsDir, 'error-%DATE%.log'),
    datePattern: 'YYYY-MM-DD',
    maxSize: '20m',
    maxFiles: '30d',
    format: fileFormat,
    level: 'error'
  });
}

// Prevent process crash from EPIPE on standard streams (e.g. when GUI launcher closes pipe)
const STDIO_EPIPE_GUARD = Symbol.for('ltth.stdioEpipeGuardInstalled');

function handleStdioError(err) {
  if (err && err.code === 'EPIPE') return;
}

function installStdioEpipeGuard() {
  if (process[STDIO_EPIPE_GUARD]) return;
  if (process.stdout && typeof process.stdout.on === 'function') {
    process.stdout.on('error', handleStdioError);
  }
  if (process.stderr && typeof process.stderr.on === 'function') {
    process.stderr.on('error', handleStdioError);
  }
  process[STDIO_EPIPE_GUARD] = true;
}

installStdioEpipeGuard();

// Create the logger
const loggerOptions = {
  level: process.env.LOG_LEVEL || 'info',
  format: fileFormat,
  exitOnError: false,
  transports: [
    // Console transport
    new winston.transports.Console({
      format: consoleFormat,
      level: 'debug'
    })
  ]
};

if (!isTestRuntime) {
  loggerOptions.transports.push(createDailyRotateFileTransport(), createErrorRotateFileTransport());
  loggerOptions.exceptionHandlers = [
    new winston.transports.File({
      filename: path.join(logsDir, 'exceptions.log'),
      format: fileFormat
    })
  ];
  loggerOptions.rejectionHandlers = [
    new winston.transports.File({
      filename: path.join(logsDir, 'rejections.log'),
      format: fileFormat
    })
  ];
}

const logger = winston.createLogger(loggerOptions);

// Add custom methods for common scenarios
logger.tiktok = (message, meta = {}) => {
  logger.info(`[TikTok] ${message}`, meta);
};

logger.api = (message, meta = {}) => {
  logger.info(`[API] ${message}`, meta);
};

logger.soundboard = (message, meta = {}) => {
  logger.debug(`[Soundboard] ${message}`, meta);
};

logger.flow = (message, meta = {}) => {
  logger.info(`[Flow] ${message}`, meta);
};

logger.obs = (message, meta = {}) => {
  logger.info(`[OBS] ${message}`, meta);
};

logger.info('Log directory initialized', { logsDir });
if (archiveResult.archived.length > 0) {
  logger.info('Archived old log files', {
    count: archiveResult.archived.length,
    archiveDir: archiveResult.archiveBaseDir
  });
}
if (archiveResult.errors.length > 0) {
  logger.warn('Some old log files could not be archived', {
    errors: archiveResult.errors
  });
}

module.exports = logger;
