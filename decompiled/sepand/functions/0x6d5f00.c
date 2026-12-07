// rea decompile_all
// name: main.(*flowQueue).clear
// address: 0x6d5f00
// body: available
// range: 0x6d5f00-0x6d6056 inclusive
// range: 0x6d6058-0x6d6075 inclusive
// non_contiguous: true
// provider: Ghidra 12.2 (ghidra)
// analysis_profile: 8de6b46d1f2a34184bf517fcde9890fb047072c2755489493353ae0a500eecee
// limitations: The session serves operations only after Ghidra reports default auto-analysis complete; incomplete analysis does not expose partial results.; Ghidra Program checkpoint mode is disabled: closing discards metadata edits; original executable bytes are unchanged. For stock ELF/PE/Mach-O on Linux/macOS, set REA_GHIDRA_CHECKPOINT_DIR to a private absolute directory before starting REA (restart MCP after changing its startup environment).; Cancelling an active Ghidra read request stops only that request when Ghidra answers it within 2000 ms, as a decompilation does (REA_GHIDRA_CANCEL_GRACE_MS, default). Cancelling an active edit (annotate_native_function, define_native_data_types, set_address_name, set_addresses_names), or a read Ghidra does not answer in time, terminates the ephemeral database and discards session annotations; the selected target remains open and the next provider query imports the original artifact again.; Default-space addresses use lowercase 0x-prefixed hexadecimal; other address spaces use <percent-encoded-space>:0x<hex>.; Ghidra Listing reports a terminal call at 0x6d6052 to 0x41c940 runtime.panicdottypeE (external=false, thunk=false, hasNoReturn=true); fallthrough is excluded by Ghidra's flow model. This records Ghidra's FunctionManager flag, not an independent verification that the callee cannot return.; Known provider defect ghidra-9996 (jump-table-flow-references-omitted): Ghidra 12.2 can omit jump-table flow references and emit incorrect decompiler output for clang -O0 x86-64 switches whose case labels start above zero. Upstream issue https://github.com/NationalSecurityAgency/ghidra/issues/9996 is closed by c93917a622211349998f641de54cfdbe0e0e5bee, milestone 12.2.1, which is not yet released. This limitation is recorded for parsed 12.2 releases whose patch is below 12.2.1, including a zero patch and a suffix, and clears on 12.2.1. REA's verified switch lane compiles with -O2 and does not cover this shape.; Pseudocode is Ghidra decompiler output, not original source and not text-equivalent to Hopper output.; External functions and functions without an analyzable body return null; other decompiler failures remain explicit.
// pseudocode: provider-specific; not original source


void main___flowQueue__clear(main_flowQueue *q,int slot,int ~r0)

{
  main_packetFlow *flow;
  int iVar1;
  int *piVar2;
  internal_abi_Type *extraout_R8;
  internal_abi_Type *have;
  int *piVar3;
  internal_abi_Type *want;
  internal_abi_Type *extraout_R10;
  int unaff_R14;
  bool bVar4;
  undefined1 uStack0000000000000000;
  main_flowQueue *pmStack0000000000000008;
  uint uStack0000000000000010;
  
                    /* Unresolved local var: int discarded@[???]
                       Unresolved local var: int class@[???] */
  while (pmStack0000000000000008 = q, uStack0000000000000010 = slot,
        &uStack0000000000000000 <= *(undefined1 **)(unaff_R14 + 0x10)) {
    runtime_morestack_noctxt();
    q = pmStack0000000000000008;
    slot = uStack0000000000000010;
  }
                    /* Unresolved local var: container/list.Element * item@[???] */
  iVar1 = 0;
  if (slot == 1) {
    iVar1 = 0x30;
  }
  if (*(int *)((int)&q->arrival[0].len + iVar1) == 0) {
    piVar2 = (int *)0x0;
  }
  else {
    piVar2 = *(int **)((int)&q->arrival[0].root.next + iVar1);
  }
  bVar4 = slot == 1;
  while( true ) {
    if (piVar2 == (int *)0x0) {
      if (slot == 0) {
        q->ackBurst = 0;
      }
      if (slot == 2) {
        q->extraAckBurst = 0;
      }
      return;
    }
                    /* Unresolved local var: container/list.Element * p@[???] */
    if ((piVar2[2] == 0) || (piVar3 = (int *)*piVar2, (int *)piVar2[2] == piVar3)) {
      piVar3 = (int *)0x0;
    }
                    /* Unresolved local var: container/list.Element * next@[???] */
    have = (internal_abi_Type *)piVar2[3];
    want = (internal_abi_Type *)&DAT_00a488a8;
    if (have != (internal_abi_Type *)&DAT_00a488a8) break;
    flow = (main_packetFlow *)piVar2[4];
    if (flow->slot == slot) {
      q->bytes[bVar4] = q->bytes[bVar4] - flow->bytes;
      if (2 < (uint)slot) {
        runtime_panicBounds();
        have = extraout_R8;
        want = extraout_R10;
        break;
      }
      q->slotBytes[slot] = q->slotBytes[slot] - flow->bytes;
      main___flowQueue__remove(q,slot,flow);
      q = pmStack0000000000000008;
      slot = uStack0000000000000010;
    }
    piVar2 = piVar3;
  }
                    /* WARNING: Subroutine does not return */
  runtime_panicdottypeE(have,want,(internal_abi_Type *)&DAT_00a8ef88);
}

