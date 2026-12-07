// rea decompile_all
// name: main.applyTCPCongestion
// address: 0x6e46e0
// body: available
// range: 0x6e46e0-0x6e4718 inclusive
// range: 0x6e4720-0x6e4964 inclusive
// non_contiguous: true
// provider: Ghidra 12.2 (ghidra)
// analysis_profile: 8de6b46d1f2a34184bf517fcde9890fb047072c2755489493353ae0a500eecee
// limitations: The session serves operations only after Ghidra reports default auto-analysis complete; incomplete analysis does not expose partial results.; Ghidra Program checkpoint mode is disabled: closing discards metadata edits; original executable bytes are unchanged. For stock ELF/PE/Mach-O on Linux/macOS, set REA_GHIDRA_CHECKPOINT_DIR to a private absolute directory before starting REA (restart MCP after changing its startup environment).; Cancelling an active Ghidra read request stops only that request when Ghidra answers it within 2000 ms, as a decompilation does (REA_GHIDRA_CANCEL_GRACE_MS, default). Cancelling an active edit (annotate_native_function, define_native_data_types, set_address_name, set_addresses_names), or a read Ghidra does not answer in time, terminates the ephemeral database and discards session annotations; the selected target remains open and the next provider query imports the original artifact again.; Default-space addresses use lowercase 0x-prefixed hexadecimal; other address spaces use <percent-encoded-space>:0x<hex>.; Known provider defect ghidra-9996 (jump-table-flow-references-omitted): Ghidra 12.2 can omit jump-table flow references and emit incorrect decompiler output for clang -O0 x86-64 switches whose case labels start above zero. Upstream issue https://github.com/NationalSecurityAgency/ghidra/issues/9996 is closed by c93917a622211349998f641de54cfdbe0e0e5bee, milestone 12.2.1, which is not yet released. This limitation is recorded for parsed 12.2 releases whose patch is below 12.2.1, including a zero patch and a suffix, and clears on 12.2.1. REA's verified switch lane compiles with -O2 and does not cover this shape.; Pseudocode is Ghidra decompiler output, not original source and not text-equivalent to Hopper output.; External functions and functions without an analyzable body return null; other decompiler failures remain explicit.
// pseudocode: provider-specific; not original source


void main_applyTCPCongestion
               (string choice,func______uint8__error_ **available,func_string__error **set,
               func____string__error_ **get,error ~r0)

{
  __string ~r0_00;
  char extraout_AL;
  char extraout_AL_00;
  int extraout_RAX;
  undefined8 *extraout_RAX_00;
  undefined8 *extraout_RAX_01;
  int iVar1;
  undefined8 *extraout_RAX_02;
  undefined8 *extraout_RAX_03;
  int extraout_RCX;
  int extraout_RBX;
  int iVar2;
  func_string__error **extraout_RBX_00;
  undefined8 *in_RSI;
  undefined8 *in_RDI;
  void *~r0_01;
  void *extraout_RDI;
  void *extraout_RDI_00;
  void *extraout_RDI_01;
  void *extraout_RDI_02;
  void *pvVar3;
  int unaff_R14;
  undefined1 auVar4 [16];
  undefined1 uStack0000000000000000;
  string in_stack_ffffffffffffffc8;
  error in_stack_ffffffffffffffd8;
  int in_stack_ffffffffffffffe8;
  
                    /* Unresolved local var: bool found@[???]
                       Unresolved local var: []uint8 data@[???]
                       Unresolved local var: error err@[???]
                       Unresolved local var: string actual@[???] */
  while (&uStack0000000000000000 <= *(undefined1 **)(unaff_R14 + 0x10)) {
    runtime_morestack_noctxt();
  }
  if (set != (func_string__error **)0x0) {
    if ((((set != (func_string__error **)0x5) || (*(sdword *)available != 0x69627563)) ||
        (*(char *)((int)available + 4) != 'c')) &&
       (((set != (func_string__error **)0x3 || (*(short *)available != 0x6262)) ||
        (*(char *)((int)available + 2) != 'r')))) {
      runtime_mallocgcSmallScanNoHeaderSC2(0x10,(internal_abi_Type *)&DAT_00a95380,true,in_RDI);
      extraout_RAX_01[1] = 0x1d;
      *extraout_RAX_01 = &DAT_007658d3;
      return;
    }
    if (set != (func_string__error **)0x0) {
      auVar4 = (**get)(in_stack_ffffffffffffffc8,in_stack_ffffffffffffffd8);
      if ((~r0_01 != (void *)0x0) || (0x1000 < auVar4._8_8_)) {
        runtime_mallocgcSmallScanNoHeaderSC2(0x10,(internal_abi_Type *)&DAT_00a95380,true,~r0_01);
        extraout_RAX_00[1] = 0x2f;
        *extraout_RAX_00 = &DAT_0076f39c;
        return;
      }
                    /* Unresolved local var: string algorithm@[???] */
      runtime_slicebytetostring
                ((runtime_tmpBuf *)0x0,auVar4._0_8_,auVar4._8_8_,in_stack_ffffffffffffffc8);
      ~r0_00.cap = in_stack_ffffffffffffffe8;
      ~r0_00.array = (string *)in_stack_ffffffffffffffd8.tab;
      ~r0_00.len = (int)in_stack_ffffffffffffffd8.data;
      strings_Fields(in_stack_ffffffffffffffc8,~r0_00);
      iVar1 = extraout_RAX;
      iVar2 = extraout_RBX;
      pvVar3 = extraout_RDI;
      do {
        if (iVar2 < 1) {
          runtime_mallocgcSmallScanNoHeaderSC2(0x10,(internal_abi_Type *)&DAT_00a95380,true,pvVar3);
          extraout_RAX_03[1] = 0x31;
          *extraout_RAX_03 = &DAT_0076ff75;
          return;
        }
        if (set == *(func_string__error ***)(iVar1 + 8)) {
          runtime_memequal();
          if (extraout_AL != '\0') {
                    /* Unresolved local var: error err@[???] */
            iVar1 = (*(code *)*in_RDI)(available,set);
            if (iVar1 != 0) {
              return;
            }
            (*(code *)*in_RSI)();
            if (extraout_RCX != 0) {
              return;
            }
            pvVar3 = extraout_RDI_01;
            if ((extraout_RBX_00 == set) &&
               (runtime_memequal(), pvVar3 = extraout_RDI_02, extraout_AL_00 != '\0')) {
              return;
            }
            runtime_mallocgcSmallScanNoHeaderSC2
                      (0x10,(internal_abi_Type *)&DAT_00a95380,true,pvVar3);
            extraout_RAX_02[1] = 0x20;
            *extraout_RAX_02 = &DAT_0076750d;
            return;
          }
          pvVar3 = extraout_RDI_00;
        }
        iVar1 = iVar1 + 0x10;
        iVar2 = iVar2 + -1;
      } while( true );
    }
  }
  return;
}

