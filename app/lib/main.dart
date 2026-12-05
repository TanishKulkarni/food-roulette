import 'package:firebase_core/firebase_core.dart';
import 'package:flutter/foundation.dart';
import 'package:flutter/material.dart';
import 'services/api_service.dart';
import 'services/push_service.dart';
import 'screens/login_screen.dart';
import 'screens/home_screen.dart';

void main() async {
  WidgetsFlutterBinding.ensureInitialized();
  if (!kIsWeb) await Firebase.initializeApp();
  final loggedIn = await ApiService.instance.loadToken();
  runApp(FoodRouletteApp(loggedIn: loggedIn));
  if (loggedIn) PushService.instance.init();
}

class FoodRouletteApp extends StatelessWidget {
  final bool loggedIn;
  const FoodRouletteApp({super.key, required this.loggedIn});

  @override
  Widget build(BuildContext context) {
    return MaterialApp(
      title: 'Food Roulette',
      debugShowCheckedModeBanner: false,
      navigatorKey: PushService.instance.navigatorKey,
      scaffoldMessengerKey: PushService.instance.messengerKey,
      theme: ThemeData(colorSchemeSeed: Colors.deepOrange, useMaterial3: true),
      home: loggedIn ? const HomeScreen() : const LoginScreen(),
    );
  }
}
