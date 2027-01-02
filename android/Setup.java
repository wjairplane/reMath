package org.wjairplane.remath;

import android.app.*;
import android.os.Bundle;
import android.graphics.Typeface;
import android.text.InputType;
import android.view.*;
import android.widget.*;
import java.io.*;
import java.util.ArrayList;

public class Setup extends Activity {
    LinearLayout page;
    EditText address, password;
    TextView status;
    ArrayList<Button> buttons = new ArrayList<>();
    String host = "", key = "";
    boolean busy;
    final int ink = 0xff162f32, accent = 0xff05695e;

    int dp(int n) { return Math.round(n * getResources().getDisplayMetrics().density); }

    void add(View v, int top) {
        LinearLayout.LayoutParams p = new LinearLayout.LayoutParams(-1, -2);
        p.topMargin = dp(top);
        page.addView(v, p);
    }

    TextView text(String s, int size, int top) {
        TextView t = new TextView(this);
        t.setText(s);
        t.setTextColor(ink);
        t.setTextSize(size);
        t.setLineSpacing(dp(2), 1);
        add(t, top);
        return t;
    }

    EditText field(String hint, int type) {
        EditText t = new EditText(this);
        t.setHint(hint);
        t.setTextColor(ink);
        t.setSingleLine();
        t.setInputType(type);
        t.setSaveEnabled(false);
        t.setImportantForAutofill(View.IMPORTANT_FOR_AUTOFILL_NO);
        t.setMinHeight(dp(50));
        add(t, 3);
        return t;
    }

    void button(String title, String action, String question) {
        Button b = new Button(this);
        b.setAllCaps(false);
        b.setText(title);
        b.setTextColor(buttons.isEmpty() ? 0xffffffff : accent);
        b.setBackgroundColor(buttons.isEmpty() ? accent : 0xffe0eeea);
        b.setOnClickListener(v -> {
            if (question == null) start(action);
            else new AlertDialog.Builder(this).setTitle(title).setMessage(question)
                .setNegativeButton("Cancel", null)
                .setPositiveButton("Continue", (d,i) -> start(action)).show();
        });
        buttons.add(b);
        add(b, 10);
    }

    @Override public void onCreate(Bundle saved) {
        super.onCreate(saved);
        getWindow().addFlags(WindowManager.LayoutParams.FLAG_SECURE);
        getWindow().setStatusBarColor(ink);
        ScrollView scroll = new ScrollView(this);
        scroll.setBackgroundColor(0xfff9faf7);
        page = new LinearLayout(this);
        page.setOrientation(LinearLayout.VERTICAL);
        page.setPadding(dp(24),dp(26),dp(24),dp(36));
        scroll.addView(page);
        setContentView(scroll);
        text("reMarkable 2    /    OS 3.29.x", 14, 0).setTextColor(accent);
        text("reMath Setup", 34, 6).setTypeface(Typeface.DEFAULT_BOLD);
        text("Keep both devices on the same trusted Wi-Fi. Use the tablet’s SSH details from Help → Copyrights and licenses.", 16, 10);
        address = field("Tablet Wi-Fi IP", InputType.TYPE_CLASS_TEXT | InputType.TYPE_TEXT_VARIATION_URI);
        password = field("Root SSH password", InputType.TYPE_CLASS_TEXT | InputType.TYPE_TEXT_VARIATION_PASSWORD);
        button("Check device", "Check device", null);
        status = text("Ready to connect. Credentials stay in memory.", 16, 14);
        status.setTextIsSelectable(true);
        text("Install  •  4.7.0 + Watch Mode", 20, 22).setTypeface(Typeface.DEFAULT_BOLD);
        text("Close notebooks and finish syncing first. Keep Setup open until it finishes.", 15, 6);
        button("Install reMath + tablet updater", "Install",
            "Install or replace reMath 4.7.0 on this tablet? This resets its update backup and can enable the XOVI command executor. Only proceed if you trust all installed mods.");
        button("Restart UI", "Restart UI", "Restart the notebook app now? Save and sync first.");
        button("Start XOVI", "Start XOVI", "Use this if XOVI is off. This will restart the notebook app. Save and sync first.");
        text("Use Restart UI if the Math button is already visible. Otherwise choose Start XOVI.", 15, 14);
        enable(true);
    }

    void enable(boolean ready) {
        busy = !ready;
        address.setEnabled(ready);
        password.setEnabled(ready);
        for (int i=0; i<buttons.size(); i++)
            buttons.get(i).setEnabled(ready && (i==0 || !key.isEmpty()));
        if (ready) getWindow().clearFlags(WindowManager.LayoutParams.FLAG_KEEP_SCREEN_ON);
        else getWindow().addFlags(WindowManager.LayoutParams.FLAG_KEEP_SCREEN_ON);
    }

    void start(String action) {
        if (busy) return;
        String ip = address.getText().toString().trim();
        String secret = password.getText().toString();
        if (ip.isEmpty() || secret.isEmpty() || secret.contains("\n") || secret.contains("\r")) {
            status.setText("Enter the tablet IP and SSH password.");
            return;
        }
        if (!host.equals(ip)) {
            host = ip;
            key = "";
            enable(true);
            if (!action.equals("Check device")) { status.setText("Check this device first."); return; }
        }
        String pin = key;
        enable(false);
        status.setText(action + " in progress…");
        new Thread(() -> {
            String result;
            try {
                String path = getApplicationInfo().nativeLibraryDir + "/libsetup.so";
                Process proc = new ProcessBuilder(path, action, ip).redirectErrorStream(true).start();
                try (Writer w = new OutputStreamWriter(proc.getOutputStream(),"UTF-8")) {
                    w.write(pin + "\n" + secret + "\n");
                }
                StringBuilder out = new StringBuilder();
                try (Reader r = new InputStreamReader(proc.getInputStream(),"UTF-8")) {
                    char[] buf = new char[1024];
                    int n;
                    while ((n=r.read(buf))!=-1) if (out.length()<8192) out.append(buf,0,n);
                }
                int exit = proc.waitFor();
                result = out.toString().trim();
                if (result.isEmpty()) result = "Setup stopped (exit " + exit + ").";
            } catch (Exception e) {
                result = "Connection failed. " + e.getMessage();
            }
            String reply = result;
            runOnUiThread(() -> {
                if (isDestroyed() || isFinishing()) return;
                enable(true);
                if (pin.isEmpty() && reply.matches("KEY SHA256:[A-Za-z0-9+/]{43}")) {
                    status.setText("Verify this tablet before continuing.");
                    new AlertDialog.Builder(this).setTitle("Trust " + ip + "?")
                        .setMessage("Compare this SSH fingerprint with a trusted record before sending your password.\n\n"+reply.substring(4))
                        .setNegativeButton("Cancel", null)
                        .setPositiveButton("Trust this session", (d,i) -> {
                            key = reply.substring(4);
                            start(action);
                        }).show();
                } else status.setText(reply);
            });
        }).start();
    }
}
