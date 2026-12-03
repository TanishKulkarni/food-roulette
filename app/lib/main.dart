import 'package:flutter/material.dart';
import 'services/api_service.dart';
import 'screens/login_screen.dart';
import 'screens/groups_screen.dart';

Future<void> main() async {
  WidgetsFlutterBinding.ensureInitialized();
  final loggedIn = await ApiService.instance.loadToken();
  runApp(FoodRouletteApp(loggedIn: loggedIn));
}

class FoodRouletteApp extends StatelessWidget {
  final bool loggedIn;
  const FoodRouletteApp({super.key, required this.loggedIn});
  @override
  Widget build(BuildContext context) {
    return MaterialApp(
      title: 'Food Roulette',
      debugShowCheckedModeBanner: false,
      theme: ThemeData(colorSchemeSeed: Colors.deepOrange, useMaterial3: true),
      home: loggedIn ? const GroupsScreen() : const LoginScreen(),
    );
  }
}
