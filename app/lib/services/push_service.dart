import 'package:firebase_messaging/firebase_messaging.dart';
import 'package:flutter/foundation.dart';
import 'package:flutter/material.dart';
import 'api_service.dart';
import '../screens/voting_screen.dart';

class PushService {
  PushService._();
  static final instance = PushService._();

  final navigatorKey = GlobalKey<NavigatorState>();
  final messengerKey = GlobalKey<ScaffoldMessengerState>();
  bool _listening = false;

  /// Call after the user is logged in.
  Future<void> init() async {
    if (kIsWeb) return; // push is Android-only for now
    try {
      final fm = FirebaseMessaging.instance;
      await fm.requestPermission();
      final token = await fm.getToken();
      if (token != null) await ApiService.instance.registerDevice(token);

      if (_listening) return;
      _listening = true;
      fm.onTokenRefresh.listen((t) => ApiService.instance.registerDevice(t));

      // tapped a notification while the app was in the background
      FirebaseMessaging.onMessageOpenedApp.listen(_open);

      // notification arrived while the app is open: show a banner
      FirebaseMessaging.onMessage.listen((m) {
        final n = m.notification;
        if (n == null) return;
        messengerKey.currentState?.showSnackBar(
          SnackBar(
            content: Text('${n.title ?? ''}  ${n.body ?? ''}'),
            duration: const Duration(seconds: 6),
            action: SnackBarAction(label: 'Open', onPressed: () => _open(m)),
          ),
        );
      });

      // app was closed and opened by tapping a notification
      final initial = await fm.getInitialMessage();
      if (initial != null) _open(initial);
    } catch (e) {
      debugPrint('push init failed: $e');
    }
  }

  void _open(RemoteMessage m) {
    final sid = m.data['session_id'];
    if (sid == null) return;
    navigatorKey.currentState?.push(
      MaterialPageRoute(builder: (_) => VotingScreen(sessionId: sid)),
    );
  }
}
