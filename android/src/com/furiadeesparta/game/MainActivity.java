package com.furiadeesparta.game;

import android.annotation.SuppressLint;
import android.app.Activity;
import android.content.Context;
import android.content.SharedPreferences;
import android.graphics.Color;
import android.os.Build;
import android.os.Bundle;
import android.os.VibrationEffect;
import android.os.Vibrator;
import android.os.VibratorManager;
import android.view.DisplayCutout;
import android.view.View;
import android.view.WindowInsets;
import android.view.WindowInsetsController;
import android.view.WindowManager;
import android.webkit.JavascriptInterface;
import android.webkit.WebChromeClient;
import android.webkit.WebSettings;
import android.webkit.WebView;
import android.webkit.WebViewClient;
import android.window.OnBackInvokedCallback;
import android.window.OnBackInvokedDispatcher;

public class MainActivity extends Activity {
    private static final String PREFS_NAME = "furia_save";
    private static final String SAVE_KEY = "save_json";
    private static final String GAME_URL = "file:///android_asset/furia_de_esparta.html";

    private WebView webView;
    private boolean pageLoaded = false;
    private float insetTopDp = 0f;
    private float insetRightDp = 0f;
    private float insetBottomDp = 0f;
    private float insetLeftDp = 0f;
    private OnBackInvokedCallback backCallback;

    @SuppressLint({"SetJavaScriptEnabled", "ClickableViewAccessibility"})
    @Override
    protected void onCreate(Bundle savedInstanceState) {
        super.onCreate(savedInstanceState);

        getWindow().addFlags(WindowManager.LayoutParams.FLAG_KEEP_SCREEN_ON);
        getWindow().getDecorView().setBackgroundColor(Color.parseColor("#120B09"));

        webView = new WebView(this);
        webView.setBackgroundColor(Color.parseColor("#120B09"));
        webView.setOverScrollMode(View.OVER_SCROLL_NEVER);
        webView.setLongClickable(false);
        webView.setOnLongClickListener(v -> true);
        webView.setHapticFeedbackEnabled(false);
        webView.setVerticalScrollBarEnabled(false);
        webView.setHorizontalScrollBarEnabled(false);

        WebSettings s = webView.getSettings();
        s.setJavaScriptEnabled(true);
        s.setDomStorageEnabled(true);
        s.setDatabaseEnabled(true);
        s.setAllowFileAccess(true);
        s.setMediaPlaybackRequiresUserGesture(false);
        s.setSupportZoom(false);
        s.setBuiltInZoomControls(false);
        s.setDisplayZoomControls(false);
        s.setUseWideViewPort(true);
        s.setLoadWithOverviewMode(true);

        webView.addJavascriptInterface(new AndroidBridge(), "AndroidBridge");
        webView.setWebChromeClient(new WebChromeClient());
        webView.setWebViewClient(new WebViewClient() {
            @Override
            public void onPageFinished(WebView view, String url) {
                super.onPageFinished(view, url);
                pageLoaded = true;
                pushInsetsToWeb();
            }
        });

        setContentView(webView);
        applyImmersiveMode();

        webView.setOnApplyWindowInsetsListener((v, insets) -> {
            updateInsetsFromWindow(insets);
            return insets;
        });
        webView.requestApplyInsets();

        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.TIRAMISU) {
            backCallback = this::handleAndroidBack;
            getOnBackInvokedDispatcher().registerOnBackInvokedCallback(
                OnBackInvokedDispatcher.PRIORITY_DEFAULT,
                backCallback
            );
        }

        webView.loadUrl(GAME_URL);
    }

    private void updateInsetsFromWindow(WindowInsets insets) {
        if (insets == null) return;
        int topPx = 0, rightPx = 0, bottomPx = 0, leftPx = 0;
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.P) {
            DisplayCutout cutout = insets.getDisplayCutout();
            if (cutout != null) {
                topPx = Math.max(topPx, cutout.getSafeInsetTop());
                rightPx = Math.max(rightPx, cutout.getSafeInsetRight());
                bottomPx = Math.max(bottomPx, cutout.getSafeInsetBottom());
                leftPx = Math.max(leftPx, cutout.getSafeInsetLeft());
            }
        }
        float density = getResources().getDisplayMetrics().density;
        if (density <= 0f) density = 1f;
        insetTopDp = topPx / density;
        insetRightDp = rightPx / density;
        insetBottomDp = bottomPx / density;
        insetLeftDp = leftPx / density;
        if (pageLoaded) {
            pushInsetsToWeb();
        }
    }

    private void pushInsetsToWeb() {
        if (webView == null) return;
        final String js = String.format(
            java.util.Locale.US,
            "window.__setAndroidInsets && window.__setAndroidInsets(%.1f, %.1f, %.1f, %.1f);",
            insetTopDp, insetRightDp, insetBottomDp, insetLeftDp
        );
        webView.post(() -> webView.evaluateJavascript(js, null));
    }

    @SuppressWarnings("deprecation")
    private void applyImmersiveMode() {
        View decor = getWindow().getDecorView();
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.R) {
            getWindow().setDecorFitsSystemWindows(false);
            WindowInsetsController ctrl = getWindow().getInsetsController();
            if (ctrl != null) {
                ctrl.hide(WindowInsets.Type.statusBars() | WindowInsets.Type.navigationBars());
                ctrl.setSystemBarsBehavior(
                    WindowInsetsController.BEHAVIOR_SHOW_TRANSIENT_BARS_BY_SWIPE
                );
            }
        } else {
            decor.setSystemUiVisibility(
                View.SYSTEM_UI_FLAG_IMMERSIVE_STICKY
                    | View.SYSTEM_UI_FLAG_LAYOUT_STABLE
                    | View.SYSTEM_UI_FLAG_LAYOUT_HIDE_NAVIGATION
                    | View.SYSTEM_UI_FLAG_LAYOUT_FULLSCREEN
                    | View.SYSTEM_UI_FLAG_HIDE_NAVIGATION
                    | View.SYSTEM_UI_FLAG_FULLSCREEN
            );
        }
    }

    private void handleAndroidBack() {
        if (webView == null || !pageLoaded) {
            finish();
            return;
        }
        webView.evaluateJavascript(
            "window.__androidBack ? window.__androidBack() : 'exit'",
            value -> {
                if (value != null && value.contains("exit")) {
                    finish();
                }
            }
        );
    }

    @SuppressWarnings("deprecation")
    @Override
    public void onBackPressed() {
        if (Build.VERSION.SDK_INT < Build.VERSION_CODES.TIRAMISU) {
            handleAndroidBack();
        } else {
            super.onBackPressed();
        }
    }

    @Override
    public void onWindowFocusChanged(boolean hasFocus) {
        super.onWindowFocusChanged(hasFocus);
        if (hasFocus) {
            applyImmersiveMode();
        }
    }

    @Override
    protected void onResume() {
        super.onResume();
        applyImmersiveMode();
        if (webView != null) {
            webView.onResume();
            webView.resumeTimers();
        }
    }

    @Override
    protected void onPause() {
        if (webView != null) {
            if (pageLoaded) {
                webView.evaluateJavascript("window.__androidPause && window.__androidPause();", null);
            }
            webView.onPause();
        }
        super.onPause();
    }

    @Override
    protected void onDestroy() {
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.TIRAMISU && backCallback != null) {
            try {
                getOnBackInvokedDispatcher().unregisterOnBackInvokedCallback(backCallback);
            } catch (Exception ignored) {}
        }
        if (webView != null) {
            webView.destroy();
            webView = null;
        }
        super.onDestroy();
    }

    private class AndroidBridge {
        @JavascriptInterface
        public boolean isAndroidApp() {
            return true;
        }

        @JavascriptInterface
        public String loadSave() {
            try {
                SharedPreferences prefs = getSharedPreferences(PREFS_NAME, Context.MODE_PRIVATE);
                return prefs.getString(SAVE_KEY, "");
            } catch (Exception e) {
                return "";
            }
        }

        @JavascriptInterface
        public void writeSave(String json) {
            try {
                if (json == null) return;
                SharedPreferences prefs = getSharedPreferences(PREFS_NAME, Context.MODE_PRIVATE);
                prefs.edit().putString(SAVE_KEY, json).apply();
            } catch (Exception ignored) {}
        }

        @SuppressWarnings("deprecation")
        @JavascriptInterface
        public void vibrate(int ms, int amp) {
            try {
                long duration = Math.max(8L, Math.min(250L, ms));
                int amplitude = Math.max(1, Math.min(255, amp));
                Vibrator vib = null;
                if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.S) {
                    VibratorManager vm = (VibratorManager) getSystemService(Context.VIBRATOR_MANAGER_SERVICE);
                    if (vm != null) vib = vm.getDefaultVibrator();
                } else {
                    vib = (Vibrator) getSystemService(Context.VIBRATOR_SERVICE);
                }
                if (vib == null || !vib.hasVibrator()) return;
                if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.O) {
                    vib.vibrate(VibrationEffect.createOneShot(duration, amplitude));
                } else {
                    vib.vibrate(duration);
                }
            } catch (Exception ignored) {}
        }

        @JavascriptInterface
        public void exitApp() {
            runOnUiThread(MainActivity.this::finish);
        }
    }
}
