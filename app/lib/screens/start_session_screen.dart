import 'package:flutter/material.dart';
import '../services/api_service.dart';
import 'voting_screen.dart';

class StartSessionScreen extends StatefulWidget {
  final String groupId;
  const StartSessionScreen({super.key, required this.groupId});
  @override
  State<StartSessionScreen> createState() => _StartSessionScreenState();
}

class _StartSessionScreenState extends State<StartSessionScreen> {
  final _restaurant = TextEditingController();
  final _prefs = TextEditingController();
  final _items = List.generate(5, (_) => TextEditingController());
  final _reasons = List.filled(5, '');
  int _minutes = 2;
  bool _loading = false, _suggesting = false;
  String? _error;

  Future<void> _suggest() async {
    if (_restaurant.text.trim().isEmpty) {
      setState(() => _error = 'Enter a restaurant first');
      return;
    }
    setState(() {
      _suggesting = true;
      _error = null;
    });
    try {
      final dishes = await ApiService.instance.suggestDishes(
        _restaurant.text.trim(),
        _prefs.text.trim(),
      );
      setState(() {
        for (var i = 0; i < 5; i++) {
          if (i < dishes.length) {
            _items[i].text = dishes[i]['name'] ?? '';
            _reasons[i] = dishes[i]['reason'] ?? '';
          } else {
            _items[i].text = '';
            _reasons[i] = '';
          }
        }
      });
    } catch (e) {
      setState(() => _error = e.toString());
    } finally {
      if (mounted) setState(() => _suggesting = false);
    }
  }

  Future<void> _start() async {
    final items = <String>[];
    final reasons = <String>[];
    for (var i = 0; i < 5; i++) {
      final name = _items[i].text.trim();
      if (name.isNotEmpty) {
        items.add(name);
        reasons.add(_reasons[i]);
      }
    }
    if (_restaurant.text.trim().isEmpty || items.length < 2) {
      setState(() => _error = 'Enter a restaurant and at least 2 dishes');
      return;
    }
    setState(() {
      _loading = true;
      _error = null;
    });
    try {
      final s = await ApiService.instance.startSession(
        widget.groupId,
        _restaurant.text.trim(),
        _minutes * 60,
        items,
        reasons,
      );
      if (!mounted) return;
      Navigator.pushReplacement(
        context,
        MaterialPageRoute(builder: (_) => VotingScreen(sessionId: s['id'])),
      );
    } catch (e) {
      setState(() => _error = e.toString());
    } finally {
      if (mounted) setState(() => _loading = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(title: const Text('Start a vote')),
      body: ListView(
        padding: const EdgeInsets.all(16),
        children: [
          TextField(
            controller: _restaurant,
            decoration: const InputDecoration(labelText: 'Restaurant'),
          ),
          TextField(
            controller: _prefs,
            decoration: const InputDecoration(
              labelText: 'Mood / preferences (optional)',
              hintText: 'e.g. spicy, veg, cheap',
            ),
          ),
          const SizedBox(height: 12),
          OutlinedButton.icon(
            icon: _suggesting
                ? const SizedBox(
                    width: 18,
                    height: 18,
                    child: CircularProgressIndicator(strokeWidth: 2),
                  )
                : const Icon(Icons.auto_awesome),
            label: Text(_suggesting ? 'Thinking...' : 'Suggest with AI'),
            onPressed: _suggesting ? null : _suggest,
          ),
          const SizedBox(height: 16),
          const Text('Dishes (2 to 5)'),
          for (var i = 0; i < 5; i++)
            TextField(
              controller: _items[i],
              onChanged: (_) => _reasons[i] = '',
              decoration: InputDecoration(
                labelText: 'Dish ${i + 1}',
                helperText: _reasons[i].isEmpty ? null : _reasons[i],
                helperMaxLines: 2,
              ),
            ),
          const SizedBox(height: 16),
          Row(
            children: [
              const Text('Timer: '),
              DropdownButton<int>(
                value: _minutes,
                items: [1, 2, 5, 10]
                    .map(
                      (m) => DropdownMenuItem(value: m, child: Text('$m min')),
                    )
                    .toList(),
                onChanged: (v) => setState(() => _minutes = v ?? 2),
              ),
            ],
          ),
          if (_error != null)
            Text(_error ?? '', style: const TextStyle(color: Colors.red)),
          const SizedBox(height: 16),
          FilledButton(
            onPressed: _loading ? null : _start,
            child: Text(_loading ? 'Starting...' : 'Start voting'),
          ),
        ],
      ),
    );
  }
}
