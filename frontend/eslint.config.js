// @ts-check
// Flat config (ESLint 9+). Migrated 1:1 from the former .eslintrc.json.
const tseslint = require('typescript-eslint');
const angular = require('angular-eslint');
const prettierRecommended = require('eslint-plugin-prettier/recommended');

module.exports = tseslint.config(
  {
    ignores: ['projects/**/*', 'dist/**/*', 'node_modules/**/*'],
  },
  {
    files: ['**/*.ts'],
    extends: [
      prettierRecommended,
      ...angular.configs.tsRecommended,
    ],
    processor: angular.processInlineTemplates,
    languageOptions: {
      parserOptions: {
        project: ['./tsconfig.json'],
        tsconfigRootDir: __dirname,
      },
    },
    rules: {
      'no-empty-function': 'off',
      '@typescript-eslint/no-empty-function': 'off',
      '@angular-eslint/no-empty-lifecycle-method': 'off',
      // New in angular-eslint's recommended set since v13. Off on purpose:
      // the app intentionally stays NgModule-based with default change
      // detection and constructor injection.
      '@angular-eslint/prefer-standalone': 'off',
      '@angular-eslint/prefer-on-push-component-change-detection': 'off',
      '@angular-eslint/prefer-inject': 'off',
      yoda: 'error',
      'require-yield': 'error',
      'require-await': 'warn',
      'prefer-destructuring': 'error',
      'prefer-const': 'error',
      'prefer-arrow-callback': 'warn',
      'no-useless-catch': 'error',
      'no-useless-escape': 'error',
      'no-useless-return': 'error',
      'no-unused-labels': 'error',
      'no-undef-init': 'off',
      'no-shadow-restricted-names': 'warn',
      'no-redeclare': 'error',
      'no-octal': 'error',
      'no-loop-func': 'error',
      'no-lonely-if': 'error',
      'no-lone-blocks': 'error',
      'no-invalid-this': 'error',
      'no-implicit-globals': 'warn',
      'no-global-assign': 'warn',
      'no-eq-null': 'warn',
      'no-empty-static-block': 'error',
      'no-empty': 'error',
      'max-depth': 'warn',
      'max-lines': 'warn',
      'max-nested-callbacks': 'warn',
      'multiline-comment-style': 'warn',
      'default-case': 'error',
      'default-case-last': 'error',
      'default-param-last': 'error',
      eqeqeq: 'warn',
      'class-methods-use-this': 'warn',
      camelcase: 'off',
      quotes: ['error', 'single'],
      '@angular-eslint/directive-selector': [
        'error',
        { type: 'attribute', prefix: 'app', style: 'camelCase' },
      ],
      '@angular-eslint/component-selector': [
        'error',
        { type: 'element', prefix: 'app', style: 'kebab-case' },
      ],
    },
  },
  {
    files: ['**/*.html'],
    extends: [...angular.configs.templateRecommended],
    rules: {},
  },
  {
    files: ['**/*.html'],
    ignores: ['**/*inline-template-*.component.html'],
    extends: [prettierRecommended],
    rules: {
      'prettier/prettier': ['error', { parser: 'angular' }],
    },
  }
);
