use std::fs;
use std::collections::HashMap;

fn calculate_difference(mp: &HashMap<char, i32>, start: char, end: char) -> i32 {
    let start_value = mp.get(&start).unwrap();
    let end_value = mp.get(&end).unwrap();
    
    let diff = end_value - start_value;
    
    if diff > 0 {
        return diff
    } else {
        return 6 + diff
    }
}

fn calculate_distance_first(mp: &HashMap<char, i32>, input_vals: Vec<char>) -> i32 {
    let mut starting_point: char = 'r';
    let mut res: i32 = 0;
    for el in input_vals.iter() {
        let diff = calculate_difference(&mp, starting_point, *el);
        res += diff;
        starting_point = *el;
    }
    return res;
}

fn calculate_difference_second(mp: &HashMap<char, i32>, input_vals: Vec<char>) -> i32 {
    let mut starting_point: char = 'r';
    let mut res: i32 = 0;

    let mut sorted_vals = input_vals.clone();

    sorted_vals.sort_by(|a, b| calculate_difference(mp, starting_point, *b).cmp(&calculate_difference(mp, starting_point, *a)));

    println!("{:?}", sorted_vals);

    for el in sorted_vals.iter() {
        let diff = calculate_difference(mp, starting_point, *el);
        res += diff;
        starting_point = *el;
    }
    return res;
}

fn main() {
    // rybryb
    println!("Hello, world!");

    let input: Vec<char> = fs::read_to_string("input.txt").expect("file should be here").chars().collect();

    let mp: HashMap<char, i32> = HashMap::from([
        ('r', 0),
		('o', 1),
		('y', 2),
		('g', 3),
		('b', 4),
		('v', 5),
    ]);

    let res = calculate_distance_first(&mp, input.clone());
    let res = calculate_difference_second(&mp, input);
    println!("Res: {res}");
}
