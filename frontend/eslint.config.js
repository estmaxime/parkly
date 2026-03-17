// @ts-check

const { defineConfig } = require('eslint/config');
const expoConfig = require('eslint-config-expo/flat');
const tseslint = require('typescript-eslint');
const simpleImportSort = require('eslint-plugin-simple-import-sort');
const unusedImports = require('eslint-plugin-unused-imports');
const eslintConfigPrettier = require('eslint-config-prettier');

/**
 * ESLint flat config for a React Native + Expo + TypeScript project.
 *
 * Layer order matters:
 *   1. expoConfig      — base rules for RN / Expo / React / Hooks / TypeScript
 *   2. Custom block    — project-specific plugins and rule overrides
 *   3. prettierConfig  — disables every ESLint formatting rule that Prettier owns
 *   4. Ignores         — paths ESLint should never touch
 */
module.exports = defineConfig([
  // ─── 1. Expo base ──────────────────────────────────────────────────────────
  // Includes: eslint-plugin-import, eslint-plugin-expo,
  //           @typescript-eslint, eslint-plugin-react, eslint-plugin-react-hooks
  expoConfig,

  // ─── 2. Project-specific plugins & rules ───────────────────────────────────
  {
    plugins: {
      // Re-declare so this config block can reference @typescript-eslint/* rules.
      // ESLint v9 flat config requires each block to own the plugins it uses.
      '@typescript-eslint': tseslint.plugin,
      'simple-import-sort': simpleImportSort,
      'unused-imports': unusedImports,
    },

    rules: {
      // ── Import ordering ────────────────────────────────────────────────────
      'simple-import-sort/imports': 'warn',
      'simple-import-sort/exports': 'warn',

      // ── Unused imports / variables ─────────────────────────────────────────
      'unused-imports/no-unused-imports': 'error',
      'unused-imports/no-unused-vars': [
        'warn',
        {
          vars: 'all',
          varsIgnorePattern: '^_',
          args: 'after-used',
          argsIgnorePattern: '^_',
        },
      ],
      'no-unused-vars': 'off',
      '@typescript-eslint/no-unused-vars': 'off',

      // ── TypeScript ─────────────────────────────────────────────────────────
      '@typescript-eslint/no-explicit-any': 'warn',
      // ── React ──────────────────────────────────────────────────────────────
      'react/react-in-jsx-scope': 'off',
      'react/prop-types': 'off',
      'react/no-unstable-nested-components': ['warn', { allowAsProps: true }],

      // ── General quality ────────────────────────────────────────────────────
      'no-console': ['warn', { allow: ['warn', 'error'] }],
    },
  },

  // ─── 3. Prettier integration ───────────────────────────────────────────────
  eslintConfigPrettier,

  // ─── 4. Global ignore patterns ─────────────────────────────────────────────
  {
    ignores: ['dist/', '.expo/', 'node_modules/', 'babel.config.js', 'expo-env.d.ts', 'scripts/'],
  },
]);
