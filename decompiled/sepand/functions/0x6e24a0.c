// rea decompile_all
// name: main.(*deadlineWriter).SetWriteDeadline
// address: 0x6e24a0
// body: available
// range: 0x6e24a0-0x6e2617 inclusive
// range: 0x6e262d-0x6e265e inclusive
// non_contiguous: true
// provider: Ghidra 12.2 (ghidra)
// analysis_profile: 8de6b46d1f2a34184bf517fcde9890fb047072c2755489493353ae0a500eecee
// limitations: The session serves operations only after Ghidra reports default auto-analysis complete; incomplete analysis does not expose partial results.; Ghidra Program checkpoint mode is disabled: closing discards metadata edits; original executable bytes are unchanged. For stock ELF/PE/Mach-O on Linux/macOS, set REA_GHIDRA_CHECKPOINT_DIR to a private absolute directory before starting REA (restart MCP after changing its startup environment).; Cancelling an active Ghidra read request stops only that request when Ghidra answers it within 2000 ms, as a decompilation does (REA_GHIDRA_CANCEL_GRACE_MS, default). Cancelling an active edit (annotate_native_function, define_native_data_types, set_address_name, set_addresses_names), or a read Ghidra does not answer in time, terminates the ephemeral database and discards session annotations; the selected target remains open and the next provider query imports the original artifact again.; Default-space addresses use lowercase 0x-prefixed hexadecimal; other address spaces use <percent-encoded-space>:0x<hex>.; Known provider defect ghidra-9996 (jump-table-flow-references-omitted): Ghidra 12.2 can omit jump-table flow references and emit incorrect decompiler output for clang -O0 x86-64 switches whose case labels start above zero. Upstream issue https://github.com/NationalSecurityAgency/ghidra/issues/9996 is closed by c93917a622211349998f641de54cfdbe0e0e5bee, milestone 12.2.1, which is not yet released. This limitation is recorded for parsed 12.2 releases whose patch is below 12.2.1, including a zero patch and a suffix, and clears on 12.2.1. REA's verified switch lane compiles with -O2 and does not cover this shape.; Pseudocode is Ghidra decompiler output, not original source and not text-equivalent to Hopper output.; External functions and functions without an analyzable body return null; other decompiler failures remain explicit.
// pseudocode: provider-specific; not original source


/* WARNING: Restarted to delay deadcode elimination for space: stack */

void main___deadlineWriter__SetWriteDeadline(main_deadlineWriter *w,time_Time t,error ~r0)

{
  time_Time u;
  char extraout_AL;
  int in_RCX;
  int in_RBX;
  int unaff_R14;
  bool bVar1;
  undefined1 uStack0000000000000000;
  time_Time in_stack_ffffffffffffff80;
  error in_stack_ffffffffffffff98;
  time_Location *in_stack_ffffffffffffffa8;
  error ~r0_local;
  code *local_20;
  sync_Mutex *local_18;
  code **local_10;
  
  while (&uStack0000000000000000 <= *(undefined1 **)(unaff_R14 + 0x10)) {
    runtime_morestack_noctxt();
  }
  LOCK();
  bVar1 = (w->mu).mu.state == 0;
  if (bVar1) {
    (w->mu).mu.state = 1;
  }
  UNLOCK();
  if (!bVar1) {
    internal_sync___Mutex__lockSlow(&(w->mu).mu);
  }
  local_20 = main___deadlineWriter__SetWriteDeadline_deferwrap1;
  local_18 = &w->mu;
  local_10 = &local_20;
  if (w->stopped != false) {
    main___deadlineWriter__SetWriteDeadline_deferwrap1();
    return;
  }
  if ((in_RBX != 0) || (in_RCX != 0)) {
    time_Now(in_stack_ffffffffffffff80);
    u.loc = in_stack_ffffffffffffffa8;
    u.wall = (uint64)in_stack_ffffffffffffff98.tab;
    u.ext = (int64)in_stack_ffffffffffffff98.data;
    time_Time_After(in_stack_ffffffffffffff80,u,SUB81(in_RBX,0));
    if (extraout_AL == '\0') {
      w->stopped = true;
    }
  }
  net_http___ResponseController__SetWriteDeadline
            (w->controller,in_stack_ffffffffffffff80,in_stack_ffffffffffffff98);
  (**local_10)();
  return;
}

