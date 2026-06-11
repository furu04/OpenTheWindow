(function () {
  var STORAGE_KEY = 'theme';
  var VALID_THEMES = ['light', 'dark', 'gold-light', 'gold-dark'];
  var root = document.documentElement;

  function applyTheme(theme) {
    if (VALID_THEMES.indexOf(theme) !== -1 && theme !== 'light') {
      root.setAttribute('data-theme', theme);
    } else {
      root.removeAttribute('data-theme');
    }
  }

  function setTheme(theme) {
    applyTheme(theme);
    try {
      localStorage.setItem(STORAGE_KEY, theme);
    } catch (e) {}
  }

  var stored = null;
  try {
    stored = localStorage.getItem(STORAGE_KEY);
  } catch (e) {}

  if (stored) {
    applyTheme(stored);
  } else if (window.matchMedia && window.matchMedia('(prefers-color-scheme: dark)').matches) {
    applyTheme('dark');
  }

  document.addEventListener('DOMContentLoaded', function () {
    var groups = Array.prototype.slice.call(document.querySelectorAll('.theme-select'));

    function closeGroup(group) {
      var trigger = group.querySelector('.theme-select-trigger');
      var menu = group.querySelector('.theme-select-menu');
      menu.hidden = true;
      trigger.setAttribute('aria-expanded', 'false');
    }

    function openGroup(group) {
      groups.forEach(closeGroup);
      var trigger = group.querySelector('.theme-select-trigger');
      var menu = group.querySelector('.theme-select-menu');
      menu.hidden = false;
      trigger.setAttribute('aria-expanded', 'true');
    }

    function syncGroups(theme) {
      groups.forEach(function (group) {
        var valueEl = group.querySelector('.theme-select-value');
        var options = group.querySelectorAll('.theme-select-option');
        options.forEach(function (option) {
          var isSelected = option.getAttribute('data-value') === theme;
          option.setAttribute('aria-selected', isSelected ? 'true' : 'false');
          if (isSelected && valueEl) {
            valueEl.textContent = option.textContent;
          }
        });
      });
    }

    function focusOption(group, option) {
      if (option) {
        option.focus();
      }
    }

    groups.forEach(function (group) {
      var trigger = group.querySelector('.theme-select-trigger');
      var options = Array.prototype.slice.call(group.querySelectorAll('.theme-select-option'));

      trigger.addEventListener('click', function () {
        if (trigger.getAttribute('aria-expanded') === 'true') {
          closeGroup(group);
        } else {
          openGroup(group);
          var selected = group.querySelector('.theme-select-option[aria-selected="true"]');
          focusOption(group, selected || options[0]);
        }
      });

      trigger.addEventListener('keydown', function (e) {
        if (e.key === 'ArrowDown' || e.key === 'ArrowUp' || e.key === 'Enter' || e.key === ' ') {
          e.preventDefault();
          openGroup(group);
          var selected = group.querySelector('.theme-select-option[aria-selected="true"]');
          focusOption(group, selected || options[0]);
        }
      });

      options.forEach(function (option, index) {
        function choose() {
          var theme = option.getAttribute('data-value');
          setTheme(theme);
          syncGroups(theme);
          closeGroup(group);
          trigger.focus();
        }

        option.addEventListener('click', choose);

        option.addEventListener('keydown', function (e) {
          switch (e.key) {
            case 'ArrowDown':
              e.preventDefault();
              focusOption(group, options[(index + 1) % options.length]);
              break;
            case 'ArrowUp':
              e.preventDefault();
              focusOption(group, options[(index - 1 + options.length) % options.length]);
              break;
            case 'Home':
              e.preventDefault();
              focusOption(group, options[0]);
              break;
            case 'End':
              e.preventDefault();
              focusOption(group, options[options.length - 1]);
              break;
            case 'Enter':
            case ' ':
              e.preventDefault();
              choose();
              break;
            case 'Escape':
              e.preventDefault();
              closeGroup(group);
              trigger.focus();
              break;
            case 'Tab':
              closeGroup(group);
              break;
          }
        });
      });
    });

    document.addEventListener('click', function (e) {
      groups.forEach(function (group) {
        if (!group.contains(e.target)) {
          closeGroup(group);
        }
      });
    });

    document.addEventListener('keydown', function (e) {
      if (e.key === 'Escape') {
        groups.forEach(closeGroup);
      }
    });

    // Color Picker Dropdown logic
    var colorPickers = Array.prototype.slice.call(document.querySelectorAll('[data-color-picker]'));

    function closeColorPicker(picker) {
      picker.removeAttribute('data-open');
      var trigger = picker.querySelector('.color-picker-trigger');
      var menu = picker.querySelector('.color-picker-menu');
      if (menu) menu.hidden = true;
      if (trigger) trigger.setAttribute('aria-expanded', 'false');
    }

    function openColorPicker(picker) {
      colorPickers.forEach(closeColorPicker);
      picker.setAttribute('data-open', 'true');
      var trigger = picker.querySelector('.color-picker-trigger');
      var menu = picker.querySelector('.color-picker-menu');
      if (menu) menu.hidden = false;
      if (trigger) trigger.setAttribute('aria-expanded', 'true');
    }

    colorPickers.forEach(function (picker) {
      var trigger = picker.querySelector('.color-picker-trigger');
      var menu = picker.querySelector('.color-picker-menu');
      var radios = Array.prototype.slice.call(picker.querySelectorAll('.color-radio'));
      var preview = picker.querySelector('.color-picker-preview');

      if (!trigger || !menu) return;

      trigger.addEventListener('click', function (e) {
        e.preventDefault();
        e.stopPropagation();
        var isOpen = picker.getAttribute('data-open') === 'true';
        if (isOpen) {
          closeColorPicker(picker);
        } else {
          openColorPicker(picker);
        }
      });

      radios.forEach(function (radio) {
        radio.addEventListener('change', function () {
          if (radio.checked && preview) {
            preview.style.backgroundColor = radio.value;
          }
        });
      });

      var swatches = Array.prototype.slice.call(picker.querySelectorAll('.color-swatch'));
      swatches.forEach(function (swatch) {
        swatch.addEventListener('click', function () {
          setTimeout(function () {
            closeColorPicker(picker);
            trigger.focus();
          }, 50);
        });
      });
    });

    document.addEventListener('click', function (e) {
      colorPickers.forEach(function (picker) {
        if (!picker.contains(e.target)) {
          closeColorPicker(picker);
        }
      });
    });

    document.addEventListener('keydown', function (e) {
      if (e.key === 'Escape') {
        colorPickers.forEach(closeColorPicker);
      }
    });

    var currentTheme = root.getAttribute('data-theme') || 'light';
    syncGroups(currentTheme);
    groups.forEach(closeGroup);
  });
})();
